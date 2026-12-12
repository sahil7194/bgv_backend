package controllers

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

// childRow is the common shape of master tables with a parent foreign key.
type childRow struct {
	ID        int32
	Name      string
	ParentID  int32
	IsActive  bool
	CreatedAt pgtype.Timestamp
	UpdatedAt pgtype.Timestamp
	DeletedAt pgtype.Timestamp
	Settings  []byte // lots only; nil for tables without settings
}

type childFilter struct {
	Search   pgtype.Text
	ParentID pgtype.Int4
	IsActive pgtype.Bool
	Trashed  pgtype.Text
	Limit    int32
	Offset   int32
}

// childStore adapts one parent-scoped master table to ChildController.
type childStore struct {
	create      func(ctx context.Context, q *db.Queries, name string, parentID int32) (childRow, error)
	get         func(ctx context.Context, q *db.Queries, id int32) (childRow, error)
	update      func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text, parentID pgtype.Int4) (childRow, error)
	list        func(ctx context.Context, q *db.Queries, f childFilter) ([]childRow, error)
	count       func(ctx context.Context, q *db.Queries, f childFilter) (int64, error)
	setActive   func(ctx context.Context, q *db.Queries, id int32, active bool) error
	delete      func(ctx context.Context, q *db.Queries, id int32) error
	restore     rowsFunc
	forceDelete rowsFunc
	parentName  func(q *db.Queries) func(context.Context, int32) (string, error)
	// setSettings replaces the row's settings JSON. Only lots set it; when nil,
	// a "settings" field in the body is ignored.
	setSettings func(ctx context.Context, q *db.Queries, id int32, settings []byte) (childRow, error)
}

// ChildController serves CRUD for levels, states, districts, talukas and lots.
type ChildController struct {
	base
	singular   string // "level"
	plural     string // "levels"
	parent     string // "team" -> request key "team_id", response key "team"
	maxNameLen int
	store      childStore
}

func newChildController(pool *pgxpool.Pool, q *db.Queries, singular, plural, parent string, maxNameLen int, store childStore) *ChildController {
	return &ChildController{base: newBase(pool, q), singular: singular, plural: plural, parent: parent, maxNameLen: maxNameLen, store: store}
}

func (c *ChildController) parentKey() string { return c.parent + "_id" }

func (c *ChildController) newRequest() *requests.ChildRequest {
	req := requests.NewChildRequest(c.parentKey())
	req.WithSettings = c.store.setSettings != nil
	return req
}

func (c *ChildController) toResource(ctx context.Context, cache refCache, row childRow) (resources.ChildResource, error) {
	parent, err := cache.get(ctx, row.ParentID, c.store.parentName(c.q))
	if err != nil {
		return resources.ChildResource{}, err
	}
	return resources.ChildResource{
		ID:        row.ID,
		Name:      row.Name,
		IsActive:  row.IsActive,
		ParentKey: c.parent,
		Parent:    parent,
		CreatedAt: resources.Timestamp(row.CreatedAt),
		UpdatedAt: resources.Timestamp(row.UpdatedAt),
		DeletedAt: resources.NullableTimestamp(row.DeletedAt),
		Settings:  row.Settings,
	}, nil
}

// Index GET /api/{plural}?search=&{parent}_id=&is_active=&trashed=&page=&per_page=
func (c *ChildController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	f := childFilter{
		Search:   lq.Text("search"),
		ParentID: lq.Int4(c.parentKey()),
		IsActive: lq.Bool("is_active"),
		Trashed:  lq.Trashed(),
		Limit:    lq.Limit(),
		Offset:   lq.Offset(),
	}
	if lq.Invalid(w) {
		return
	}

	rows, err := c.store.list(r.Context(), c.q, f)
	if err != nil {
		serverError(w, "list "+c.plural, err)
		return
	}
	total, err := c.store.count(r.Context(), c.q, f)
	if err != nil {
		serverError(w, "count "+c.plural, err)
		return
	}
	cache := refCache{}
	items := make([]resources.ChildResource, 0, len(rows))
	for _, row := range rows {
		res, err := c.toResource(r.Context(), cache, row)
		if err != nil {
			serverError(w, "list "+c.plural, err)
			return
		}
		items = append(items, res)
	}
	utils.Paginated(w, c.plural+" fetched successfully", items, lq.Meta(total))
}

// Store POST /api/{plural}
func (c *ChildController) Store(w http.ResponseWriter, r *http.Request) {
	req := c.newRequest()
	if !decode(w, r, req, func() map[string]string { return req.Validate(false, c.maxNameLen) }) {
		return
	}

	var row childRow
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		if row, err = c.store.create(r.Context(), q, *req.Name, req.ParentID.Int32()); err != nil {
			return err
		}
		if req.Settings != nil {
			if row, err = c.store.setSettings(r.Context(), q, row.ID, req.Settings); err != nil {
				return err
			}
		}
		if req.IsActive != nil && !*req.IsActive {
			row.IsActive = false
			return c.store.setActive(r.Context(), q, row.ID, false)
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "create "+c.singular, err)
		return
	}
	c.respond(w, r, http.StatusCreated, c.singular+" created successfully", row)
}

// Show GET /api/{plural}/{id}
func (c *ChildController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	row, err := c.store.get(r.Context(), c.q, id)
	if err != nil {
		writeDBError(w, "show "+c.singular, err)
		return
	}
	c.respond(w, r, http.StatusOK, c.singular+" fetched successfully", row)
}

// Update PUT|PATCH /api/{plural}/{id} — omitted fields keep their current value.
func (c *ChildController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req := c.newRequest()
	if !decode(w, r, req, func() map[string]string { return req.Validate(true, c.maxNameLen) }) {
		return
	}

	var row childRow
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		if row, err = c.store.update(r.Context(), q, id, optText(req.Name), optInt4(req.ParentID)); err != nil {
			return err
		}
		if req.Settings != nil {
			if row, err = c.store.setSettings(r.Context(), q, id, req.Settings); err != nil {
				return err
			}
		}
		if req.IsActive != nil && *req.IsActive != row.IsActive {
			row.IsActive = *req.IsActive
			return c.store.setActive(r.Context(), q, id, *req.IsActive)
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "update "+c.singular, err)
		return
	}
	c.respond(w, r, http.StatusOK, c.singular+" updated successfully", row)
}

// Destroy DELETE /api/{plural}/{id}
func (c *ChildController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := c.store.get(r.Context(), c.q, id); err != nil {
		writeDBError(w, "delete "+c.singular, err)
		return
	}
	if err := c.store.delete(r.Context(), c.q, id); err != nil {
		writeDeleteError(w, "delete "+c.singular, err)
		return
	}
	utils.Success(w, http.StatusOK, c.singular+" deleted successfully", nil)
}

// Restore POST /api/{plural}/{id}/restore
func (c *ChildController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, c.singular, id, c.store.restore, c.live) {
		return
	}
	row, err := c.store.get(r.Context(), c.q, id)
	if err != nil {
		writeDBError(w, "restore "+c.singular, err)
		return
	}
	c.respond(w, r, http.StatusOK, c.singular+" restored successfully", row)
}

// ForceDelete DELETE /api/{plural}/{id}/force
func (c *ChildController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, c.singular, id, c.store.forceDelete, c.live)
	}
}

func (c *ChildController) live(ctx context.Context, id int32) error {
	_, err := c.store.get(ctx, c.q, id)
	return err
}

func (c *ChildController) respond(w http.ResponseWriter, r *http.Request, status int, msg string, row childRow) {
	res, err := c.toResource(r.Context(), refCache{}, row)
	if err != nil {
		serverError(w, c.singular+" resource", err)
		return
	}
	utils.Success(w, status, msg, res)
}
