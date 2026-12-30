package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
)

// base holds what every resource controller needs.
type base struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func newBase(pool *pgxpool.Pool, q *db.Queries) base {
	return base{pool: pool, q: q}
}

// inTx runs fn inside a transaction and commits if it returns nil.
func (b base) inTx(ctx context.Context, fn func(q *db.Queries) error) error {
	return pgx.BeginFunc(ctx, b.pool, func(tx pgx.Tx) error {
		return fn(b.q.WithTx(tx))
	})
}

// ---------- request parsing ----------

// pathID reads the {id} path value; writes a 400 and returns false when invalid.
func pathID(w http.ResponseWriter, r *http.Request) (int32, bool) {
	n, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || n <= 0 {
		utils.Error(w, http.StatusBadRequest, "id must be a positive integer")
		return 0, false
	}
	return int32(n), true
}

// listQuery parses pagination and filter query params, collecting errors.
type listQuery struct {
	values  url.Values
	errs    map[string]string
	Page    int32
	PerPage int32
}

func newListQuery(r *http.Request) *listQuery {
	q := &listQuery{values: r.URL.Query(), errs: map[string]string{}, Page: 1, PerPage: defaultPerPage}
	if v := q.values.Get("page"); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil || n < 1 {
			q.errs["page"] = "page must be a positive integer"
		} else {
			q.Page = int32(n)
		}
	}
	if v := q.values.Get("per_page"); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil || n < 1 || n > maxPerPage {
			q.errs["per_page"] = "per_page must be between 1 and 100"
		} else {
			q.PerPage = int32(n)
		}
	}
	return q
}

func (q *listQuery) Limit() int32  { return q.PerPage }
func (q *listQuery) Offset() int32 { return (q.Page - 1) * q.PerPage }

func (q *listQuery) Text(key string) pgtype.Text {
	v := strings.TrimSpace(q.values.Get(key))
	return pgtype.Text{String: v, Valid: v != ""}
}

func (q *listQuery) Int4(key string) pgtype.Int4 {
	v := q.values.Get(key)
	if v == "" {
		return pgtype.Int4{}
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil || n <= 0 {
		q.errs[key] = key + " must be a positive integer"
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(n), Valid: true}
}

// Int32List reads a comma-separated list of ids ("6,7,8"); nil when missing.
func (q *listQuery) Int32List(key string) []int32 {
	v := q.values.Get(key)
	if v == "" {
		return nil
	}
	var out []int32
	for _, part := range strings.Split(v, ",") {
		n, err := strconv.ParseInt(strings.TrimSpace(part), 10, 32)
		if err != nil || n <= 0 {
			q.errs[key] = key + " must be a comma-separated list of positive integers"
			return nil
		}
		out = append(out, int32(n))
	}
	return out
}

func (q *listQuery) Bool(key string) pgtype.Bool {
	v := q.values.Get(key)
	if v == "" {
		return pgtype.Bool{}
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		q.errs[key] = key + " must be true or false"
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: b, Valid: true}
}

// Invalid writes a 422 when any query param was bad.
func (q *listQuery) Invalid(w http.ResponseWriter) bool {
	if len(q.errs) == 0 {
		return false
	}
	utils.ValidationError(w, q.errs)
	return true
}

func (q *listQuery) Meta(total int64) *utils.PaginationMeta {
	return utils.NewPaginationMeta(q.Page, q.PerPage, total)
}

// decode reads the JSON body and runs validate; writes the error response and returns false on failure.
func decode(w http.ResponseWriter, r *http.Request, dst any, validate func() map[string]string) bool {
	if err := utils.DecodeJSON(w, r, dst); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return false
	}
	if errs := validate(); len(errs) > 0 {
		utils.ValidationError(w, errs)
		return false
	}
	return true
}

// mapSlice converts db rows to resources.
func mapSlice[T, R any](rows []T, fn func(T) R) []R {
	out := make([]R, len(rows))
	for i, row := range rows {
		out[i] = fn(row)
	}
	return out
}

// ---------- pgtype helpers ----------

func optText(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func optBool(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

func optInt4[T ~int32](v *T) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}

// ---------- relation lookups ----------

// refCache memoises {id, name} lookups within a single request so list
// endpoints do not refetch the same parent for every row.
type refCache map[int32]*resources.IDName

func (c refCache) get(ctx context.Context, id int32, fetch func(context.Context, int32) (string, error)) (*resources.IDName, error) {
	if ref, ok := c[id]; ok {
		return ref, nil
	}
	name, err := fetch(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		c[id] = nil
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	ref := &resources.IDName{ID: id, Name: name}
	c[id] = ref
	return ref, nil
}

func (c refCache) opt(ctx context.Context, id pgtype.Int4, fetch func(context.Context, int32) (string, error)) (*resources.IDName, error) {
	if !id.Valid {
		return nil, nil
	}
	return c.get(ctx, id.Int32, fetch)
}

// ---------- error responses ----------

func serverError(w http.ResponseWriter, op string, err error) {
	log.Printf("%s: %v", op, err)
	utils.Error(w, http.StatusInternalServerError, "something went wrong")
}

// fieldErrors lets code inside a transaction abort with a 422 validation response.
type fieldErrors map[string]string

func (e fieldErrors) Error() string { return "validation failed" }

// writeDBError maps database errors from reads/creates/updates to HTTP responses.
func writeDBError(w http.ResponseWriter, op string, err error) {
	var fe fieldErrors
	if errors.As(err, &fe) {
		utils.ValidationError(w, fe)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		utils.Error(w, http.StatusNotFound, "record not found")
		return
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		field := constraintField(pgErr)
		switch pgErr.Code {
		case "23503": // foreign_key_violation
			utils.ValidationError(w, map[string]string{field: "selected " + field + " does not exist"})
			return
		case "23505": // unique_violation
			utils.WriteJSON(w, http.StatusConflict, utils.Response{
				Success: false,
				Message: field + " has already been taken",
				Errors:  map[string]string{field: field + " has already been taken"},
			})
			return
		case "22001": // string_data_right_truncation
			utils.Error(w, http.StatusUnprocessableEntity, "a value is too long")
			return
		}
	}
	serverError(w, op, err)
}

// writeDeleteError maps errors from deletes; a foreign key hit means the row is still referenced.
func writeDeleteError(w http.ResponseWriter, op string, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		utils.Error(w, http.StatusConflict, "record is in use by other records and cannot be deleted")
		return
	}
	writeDBError(w, op, err)
}

// constraintField derives the column from Postgres' default constraint names,
// e.g. "users_team_id_fkey" on table "users" -> "team_id", "users_email_key" -> "email".
func constraintField(pgErr *pgconn.PgError) string {
	name := strings.TrimPrefix(pgErr.ConstraintName, pgErr.TableName+"_")
	for _, suffix := range []string{"_fkey", "_key"} {
		name = strings.TrimSuffix(name, suffix)
	}
	if name == "" {
		return "record"
	}
	return name
}
