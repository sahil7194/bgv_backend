package controllers

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	db "backend_bgv/db/sqlc"
	"backend_bgv/utils"
)

// Soft-delete actions shared by every resource controller:
//
//	GET    /api/{plural}?trashed=only|with   list soft-deleted rows too
//	POST   /api/{plural}/{id}/restore        undo a soft delete
//	DELETE /api/{plural}/{id}/force          permanently delete a soft-deleted row

// rowsFunc matches sqlc's :execrows methods as method expressions,
// e.g. (*db.Queries).RestoreTeam. A result of 0 means no soft-deleted row has that id.
type rowsFunc func(q *db.Queries, ctx context.Context, id int32) (int64, error)

// Trashed reads ?trashed=: empty (live rows only), "only" (soft-deleted rows) or "with" (both).
func (q *listQuery) Trashed() pgtype.Text {
	v := q.values.Get("trashed")
	switch v {
	case "":
		return pgtype.Text{}
	case "only", "with":
		return pgtype.Text{String: v, Valid: true}
	}
	q.errs["trashed"] = "trashed must be only or with"
	return pgtype.Text{}
}

// restoreRow runs restore in a transaction. It returns true when the row came back;
// otherwise it has already written the error response. live fetches the row only if
// it is not deleted, to answer 409 (not deleted) rather than 404 (no such row).
func (b base) restoreRow(w http.ResponseWriter, r *http.Request, singular string, id int32,
	restore rowsFunc, live func(context.Context, int32) error) bool {
	var n int64
	err := b.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		n, err = restore(q, r.Context(), id)
		return err
	})
	if err != nil {
		writeRestoreError(w, "restore "+singular, err)
		return false
	}
	if n == 0 {
		writeTrashMiss(w, r, id, live, singular+" is not deleted")
		return false
	}
	return true
}

// forceDeleteRow permanently deletes a soft-deleted row and writes the response.
func (b base) forceDeleteRow(w http.ResponseWriter, r *http.Request, singular string, id int32,
	forceDelete rowsFunc, live func(context.Context, int32) error) {
	var n int64
	err := b.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		n, err = forceDelete(q, r.Context(), id)
		return err
	})
	if err != nil {
		writeDeleteError(w, "force delete "+singular, err)
		return
	}
	if n == 0 {
		writeTrashMiss(w, r, id, live, singular+" must be deleted before it can be permanently deleted")
		return
	}
	utils.Success(w, http.StatusOK, singular+" permanently deleted", nil)
}

// liveCheck turns a "get live row by id" query into the check restoreRow needs.
func liveCheck[T any](get func(context.Context, int32) (T, error)) func(context.Context, int32) error {
	return func(ctx context.Context, id int32) error {
		_, err := get(ctx, id)
		return err
	}
}

// writeTrashMiss answers a restore or force delete that matched no soft-deleted row:
// 409 when the row exists but is not deleted, otherwise 404.
func writeTrashMiss(w http.ResponseWriter, r *http.Request, id int32, live func(context.Context, int32) error, conflict string) {
	err := live(r.Context(), id)
	switch {
	case err == nil:
		utils.Error(w, http.StatusConflict, conflict)
	case errors.Is(err, pgx.ErrNoRows):
		utils.Error(w, http.StatusNotFound, "record not found")
	default:
		serverError(w, "trash lookup", err)
	}
}

// writeRestoreError maps restore failures: a deleted parent (23503 from the
// soft-delete trigger) must be restored first; a reused unique value is a 409.
func writeRestoreError(w http.ResponseWriter, op string, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		field := constraintField(pgErr)
		utils.WriteJSON(w, http.StatusConflict, utils.Response{
			Success: false,
			Message: "restore the related " + field + " record first",
			Errors:  map[string]string{field: "selected " + field + " is deleted"},
		})
		return
	}
	writeDBError(w, op, err)
}
