package controllers

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

type VerificationStatusController struct {
	base
}

func NewVerificationStatusController(pool *pgxpool.Pool, q *db.Queries) *VerificationStatusController {
	return &VerificationStatusController{base: newBase(pool, q)}
}

// Index GET /api/verification-statuses?search=&type=&is_active=&trashed=&page=&per_page=
func (c *VerificationStatusController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	p := db.ListVerificationStatusesParams{
		Search:   lq.Text("search"),
		Type:     lq.Text("type"),
		IsActive: lq.Bool("is_active"),
		Trashed:  lq.Trashed(),
		Limit:    lq.Limit(),
		Offset:   lq.Offset(),
	}
	if lq.Invalid(w) {
		return
	}

	rows, err := c.q.ListVerificationStatuses(r.Context(), p)
	if err != nil {
		serverError(w, "list verification statuses", err)
		return
	}
	total, err := c.q.CountVerificationStatuses(r.Context(), db.CountVerificationStatusesParams{Search: p.Search, Type: p.Type, IsActive: p.IsActive, Trashed: p.Trashed})
	if err != nil {
		serverError(w, "count verification statuses", err)
		return
	}
	utils.Paginated(w, "verification statuses fetched successfully", mapSlice(rows, resources.NewVerificationStatusResource), lq.Meta(total))
}

// Store POST /api/verification-statuses
func (c *VerificationStatusController) Store(w http.ResponseWriter, r *http.Request) {
	var req requests.VerificationStatusRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(false) }) {
		return
	}

	var row db.VerificationStatus
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		row, err = q.CreateVerificationStatus(r.Context(), db.CreateVerificationStatusParams{
			Title:        *req.Title,
			Description:  optText(req.Description),
			Type:         optText(req.Type),
			ShowOnReport: optText(req.ShowOnReport),
		})
		if err != nil {
			return err
		}
		if req.IsActive != nil && !*req.IsActive {
			row.IsActive = false
			return q.SetVerificationStatusActive(r.Context(), db.SetVerificationStatusActiveParams{ID: row.ID, IsActive: false})
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "create verification status", err)
		return
	}
	utils.Success(w, http.StatusCreated, "verification status created successfully", resources.NewVerificationStatusResource(row))
}

// Show GET /api/verification-statuses/{id}
func (c *VerificationStatusController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	row, err := c.q.GetVerificationStatusByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "show verification status", err)
		return
	}
	utils.Success(w, http.StatusOK, "verification status fetched successfully", resources.NewVerificationStatusResource(row))
}

// Update PUT|PATCH /api/verification-statuses/{id} — omitted fields keep their current value.
func (c *VerificationStatusController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.VerificationStatusRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(true) }) {
		return
	}

	var row db.VerificationStatus
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		row, err = q.UpdateVerificationStatus(r.Context(), db.UpdateVerificationStatusParams{
			ID:           id,
			Title:        optText(req.Title),
			Description:  optText(req.Description),
			Type:         optText(req.Type),
			ShowOnReport: optText(req.ShowOnReport),
		})
		if err != nil {
			return err
		}
		if req.IsActive != nil && *req.IsActive != row.IsActive {
			row.IsActive = *req.IsActive
			return q.SetVerificationStatusActive(r.Context(), db.SetVerificationStatusActiveParams{ID: id, IsActive: *req.IsActive})
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "update verification status", err)
		return
	}
	utils.Success(w, http.StatusOK, "verification status updated successfully", resources.NewVerificationStatusResource(row))
}

// Destroy DELETE /api/verification-statuses/{id}
func (c *VerificationStatusController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := c.q.GetVerificationStatusByID(r.Context(), id); err != nil {
		writeDBError(w, "delete verification status", err)
		return
	}
	if err := c.q.DeleteVerificationStatus(r.Context(), id); err != nil {
		writeDeleteError(w, "delete verification status", err)
		return
	}
	utils.Success(w, http.StatusOK, "verification status deleted successfully", nil)
}

// Restore POST /api/verification-statuses/{id}/restore
func (c *VerificationStatusController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, "verification status", id, (*db.Queries).RestoreVerificationStatus, liveCheck(c.q.GetVerificationStatusByID)) {
		return
	}
	row, err := c.q.GetVerificationStatusByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "restore verification status", err)
		return
	}
	utils.Success(w, http.StatusOK, "verification status restored successfully", resources.NewVerificationStatusResource(row))
}

// ForceDelete DELETE /api/verification-statuses/{id}/force
func (c *VerificationStatusController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, "verification status", id, (*db.Queries).ForceDeleteVerificationStatus, liveCheck(c.q.GetVerificationStatusByID))
	}
}

// verificationStatusName is a lookup used for nested {id, name} relations.
func verificationStatusName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		v, err := q.GetVerificationStatusByIDWithTrashed(ctx, id)
		return v.Title, err
	}
}
