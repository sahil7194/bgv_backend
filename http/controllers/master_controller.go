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

// nameStore adapts one "name + is_active" master table (teams, countries,
// address types, contact types) to MasterController.
type nameStore struct {
	create      func(ctx context.Context, q *db.Queries, name string) (resources.MasterResource, error)
	get         func(ctx context.Context, q *db.Queries, id int32) (resources.MasterResource, error)
	update      func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text) (resources.MasterResource, error)
	list        func(ctx context.Context, q *db.Queries, f nameFilter) ([]resources.MasterResource, error)
	count       func(ctx context.Context, q *db.Queries, f nameFilter) (int64, error)
	setActive   func(ctx context.Context, q *db.Queries, id int32, active bool) error
	delete      func(ctx context.Context, q *db.Queries, id int32) error
	restore     rowsFunc
	forceDelete rowsFunc
}

type nameFilter struct {
	Search   pgtype.Text
	IsActive pgtype.Bool
	Trashed  pgtype.Text
	Limit    int32
	Offset   int32
}

// MasterController serves CRUD for a simple name-only master table.
type MasterController struct {
	base
	singular   string // "team"
	plural     string // "teams"
	maxNameLen int
	store      nameStore
}

func newMasterController(pool *pgxpool.Pool, q *db.Queries, singular, plural string, maxNameLen int, store nameStore) *MasterController {
	return &MasterController{base: newBase(pool, q), singular: singular, plural: plural, maxNameLen: maxNameLen, store: store}
}

// Index GET /api/{plural}?search=&is_active=&trashed=&page=&per_page=
func (c *MasterController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	f := nameFilter{Search: lq.Text("search"), IsActive: lq.Bool("is_active"), Trashed: lq.Trashed(), Limit: lq.Limit(), Offset: lq.Offset()}
	if lq.Invalid(w) {
		return
	}

	items, err := c.store.list(r.Context(), c.q, f)
	if err != nil {
		serverError(w, "list "+c.plural, err)
		return
	}
	total, err := c.store.count(r.Context(), c.q, f)
	if err != nil {
		serverError(w, "count "+c.plural, err)
		return
	}
	utils.Paginated(w, c.plural+" fetched successfully", items, lq.Meta(total))
}

// Store POST /api/{plural}
func (c *MasterController) Store(w http.ResponseWriter, r *http.Request) {
	var req requests.NameRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(false, c.maxNameLen) }) {
		return
	}

	var res resources.MasterResource
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		if res, err = c.store.create(r.Context(), q, *req.Name); err != nil {
			return err
		}
		if req.IsActive != nil && !*req.IsActive {
			if err := c.store.setActive(r.Context(), q, res.ID, false); err != nil {
				return err
			}
			res.IsActive = false
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "create "+c.singular, err)
		return
	}
	utils.Success(w, http.StatusCreated, c.singular+" created successfully", res)
}

// Show GET /api/{plural}/{id}
func (c *MasterController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := c.store.get(r.Context(), c.q, id)
	if err != nil {
		writeDBError(w, "show "+c.singular, err)
		return
	}
	utils.Success(w, http.StatusOK, c.singular+" fetched successfully", res)
}

// Update PUT|PATCH /api/{plural}/{id} — omitted fields keep their current value.
func (c *MasterController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.NameRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(true, c.maxNameLen) }) {
		return
	}

	var res resources.MasterResource
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		if res, err = c.store.update(r.Context(), q, id, optText(req.Name)); err != nil {
			return err
		}
		if req.IsActive != nil && *req.IsActive != res.IsActive {
			if err := c.store.setActive(r.Context(), q, id, *req.IsActive); err != nil {
				return err
			}
			res.IsActive = *req.IsActive
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "update "+c.singular, err)
		return
	}
	utils.Success(w, http.StatusOK, c.singular+" updated successfully", res)
}

// Destroy DELETE /api/{plural}/{id}
func (c *MasterController) Destroy(w http.ResponseWriter, r *http.Request) {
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
func (c *MasterController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, c.singular, id, c.store.restore, c.live) {
		return
	}
	res, err := c.store.get(r.Context(), c.q, id)
	if err != nil {
		writeDBError(w, "restore "+c.singular, err)
		return
	}
	utils.Success(w, http.StatusOK, c.singular+" restored successfully", res)
}

// ForceDelete DELETE /api/{plural}/{id}/force
func (c *MasterController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, c.singular, id, c.store.forceDelete, c.live)
	}
}

func (c *MasterController) live(ctx context.Context, id int32) error {
	_, err := c.store.get(ctx, c.q, id)
	return err
}
