package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

// verificationStore adapts one verification table, expressed in IdentityVerification types.
type verificationStore struct {
	create      func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error)
	get         func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error)
	update      func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error)
	list        func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error)
	count       func(ctx context.Context, q *db.Queries, p db.CountIdentityVerificationsParams) (int64, error)
	delete      func(ctx context.Context, q *db.Queries, id int32) error
	restore     rowsFunc
	forceDelete rowsFunc
}

// VerificationController serves CRUD for every *-verifications resource.
type VerificationController struct {
	base
	singular string
	plural   string
	// Table name, for the type-specific columns in verificationFields.
	table string
	store verificationStore
}

func newVerificationController(pool *pgxpool.Pool, q *db.Queries, singular, plural, table string, store verificationStore) *VerificationController {
	return &VerificationController{base: newBase(pool, q), singular: singular, plural: plural, table: table, store: store}
}

// dataCipher encrypts secret columns (PCC portal password). Set once by SetDataCipher.
var dataCipher *utils.Cipher

// SetDataCipher sets the cipher used for encrypted verification columns.
func SetDataCipher(c *utils.Cipher) { dataCipher = c }

const maxVerificationBody = 1 << 20

// decodeVerification reads the body into req (shared columns) and the type-specific
// columns. Writes a 400/422 and returns ok=false when the body is bad.
func (c *VerificationController) decodeVerification(w http.ResponseWriter, r *http.Request, req *requests.VerificationRequest, partial bool) (map[string]any, bool) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxVerificationBody))
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "request body is too large")
		return nil, false
	}
	var body map[string]json.RawMessage
	if len(raw) == 0 {
		utils.Error(w, http.StatusBadRequest, "request body is empty")
		return nil, false
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		utils.Error(w, http.StatusBadRequest, "request body must be a JSON object")
		return nil, false
	}
	if err := json.Unmarshal(raw, req); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field != "" {
			utils.Error(w, http.StatusBadRequest, fmt.Sprintf("field %q has an invalid type", typeErr.Field))
		} else {
			utils.Error(w, http.StatusBadRequest, "request body must be valid JSON")
		}
		return nil, false
	}
	errs := req.Validate(partial)
	values, fieldErrs, err := parseFields(c.table, body, dataCipher)
	if err != nil {
		serverError(w, "encrypt "+c.singular, err)
		return nil, false
	}
	for k, v := range fieldErrs {
		errs[k] = v
	}
	if len(errs) > 0 {
		utils.ValidationError(w, errs)
		return nil, false
	}
	return values, true
}

// save runs write (the shared columns) and stores the type-specific values in one transaction.
func (c *VerificationController) save(ctx context.Context, values map[string]any, write func(q *db.Queries) (db.IdentityVerification, error)) (db.IdentityVerification, error) {
	var v db.IdentityVerification
	err := pgx.BeginFunc(ctx, c.pool, func(tx pgx.Tx) error {
		var err error
		if v, err = write(c.q.WithTx(tx)); err != nil {
			return err
		}
		return writeFields(ctx, tx, c.table, v.ID, values)
	})
	return v, err
}

type verificationRefs struct{ statuses, employees refCache }

func newVerificationRefs() verificationRefs {
	return verificationRefs{statuses: refCache{}, employees: refCache{}}
}

func (c *VerificationController) toResource(ctx context.Context, refs verificationRefs, v db.IdentityVerification) (resources.VerificationResource, error) {
	res := resources.NewVerificationResource(v)
	var err error
	if res.VerificationStatus, err = refs.statuses.get(ctx, v.VerificationStatusID, verificationStatusName(c.q)); err != nil {
		return res, err
	}
	if res.Employee, err = refs.employees.get(ctx, v.EmployeeID, employeeName(c.q)); err != nil {
		return res, err
	}
	return res, nil
}

// respond writes one record with its type-specific columns, secrets included.
func (c *VerificationController) respond(w http.ResponseWriter, r *http.Request, status int, msg string, v db.IdentityVerification) {
	res, err := c.toResource(r.Context(), newVerificationRefs(), v)
	if err != nil {
		serverError(w, c.singular+" resource", err)
		return
	}
	fields, err := readFields(r.Context(), c.pool, c.table, []int32{v.ID}, true, dataCipher)
	if err != nil {
		serverError(w, c.singular+" fields", err)
		return
	}
	utils.Success(w, status, msg, verificationOut{base: res, fields: fields[v.ID]})
}

func optTimestamp(s *string) pgtype.Timestamp {
	if s == nil || *s == "" {
		return pgtype.Timestamp{}
	}
	t, err := requests.ParseDateTime(*s) // already validated
	if err != nil {
		return pgtype.Timestamp{}
	}
	return pgtype.Timestamp{Time: t, Valid: true}
}

// Index GET /api/{type}-verifications?employee_id=&verification_status_id=&is_initiated=&trashed=&page=&per_page=
func (c *VerificationController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	p := db.ListIdentityVerificationsParams{
		EmployeeID:           lq.Int4("employee_id"),
		VerificationStatusID: lq.Int4("verification_status_id"),
		IsInitiated:          lq.Bool("is_initiated"),
		Trashed:              lq.Trashed(),
		Limit:                lq.Limit(),
		Offset:               lq.Offset(),
	}
	if lq.Invalid(w) {
		return
	}
	rows, err := c.store.list(r.Context(), c.q, p)
	if err != nil {
		serverError(w, "list "+c.plural, err)
		return
	}
	total, err := c.store.count(r.Context(), c.q, db.CountIdentityVerificationsParams{
		EmployeeID: p.EmployeeID, VerificationStatusID: p.VerificationStatusID, IsInitiated: p.IsInitiated, Trashed: p.Trashed,
	})
	if err != nil {
		serverError(w, "count "+c.plural, err)
		return
	}
	ids := make([]int32, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	// Lists never carry secrets.
	fields, err := readFields(r.Context(), c.pool, c.table, ids, false, dataCipher)
	if err != nil {
		serverError(w, "list "+c.plural+" fields", err)
		return
	}
	refs := newVerificationRefs()
	items := make([]verificationOut, 0, len(rows))
	for _, row := range rows {
		res, err := c.toResource(r.Context(), refs, row)
		if err != nil {
			serverError(w, "list "+c.plural, err)
			return
		}
		items = append(items, verificationOut{base: res, fields: fields[row.ID]})
	}
	utils.Paginated(w, c.plural+" fetched successfully", items, lq.Meta(total))
}

// Store POST /api/{type}-verifications
func (c *VerificationController) Store(w http.ResponseWriter, r *http.Request) {
	var req requests.VerificationRequest
	values, ok := c.decodeVerification(w, r, &req, false)
	if !ok {
		return
	}
	v, err := c.save(r.Context(), values, func(q *db.Queries) (db.IdentityVerification, error) {
		if err := checkStatusType(r.Context(), q, req.VerificationStatusID.Int32(), statusTypeVerification, "verification_status_id"); err != nil {
			return db.IdentityVerification{}, err
		}
		return c.store.create(r.Context(), q, db.CreateIdentityVerificationParams{
			EmployeeID:           req.EmployeeID.Int32(),
			VerificationStatusID: req.VerificationStatusID.Int32(),
			ClientReview:         optText(req.ClientReview),
			InitiatedAt:          optTimestamp(req.InitiatedAt),
		})
	})
	if err != nil {
		writeDBError(w, "create "+c.singular, err)
		return
	}
	c.respond(w, r, http.StatusCreated, c.singular+" created successfully", v)
}

// Show GET /api/{type}-verifications/{id}
func (c *VerificationController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	v, err := c.store.get(r.Context(), c.q, id)
	if err != nil {
		writeDBError(w, "show "+c.singular, err)
		return
	}
	c.respond(w, r, http.StatusOK, c.singular+" fetched successfully", v)
}

// Update PUT|PATCH /api/{type}-verifications/{id} — omitted fields keep their current value.
func (c *VerificationController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.VerificationRequest
	values, ok := c.decodeVerification(w, r, &req, true)
	if !ok {
		return
	}
	v, err := c.save(r.Context(), values, func(q *db.Queries) (db.IdentityVerification, error) {
		if req.VerificationStatusID != nil {
			if err := checkStatusType(r.Context(), q, req.VerificationStatusID.Int32(), statusTypeVerification, "verification_status_id"); err != nil {
				return db.IdentityVerification{}, err
			}
		}
		return c.store.update(r.Context(), q, db.UpdateIdentityVerificationParams{
			ID:                   id,
			EmployeeID:           optInt4(req.EmployeeID),
			VerificationStatusID: optInt4(req.VerificationStatusID),
			ClientReview:         optText(req.ClientReview),
			InitiatedAt:          optTimestamp(req.InitiatedAt),
		})
	})
	if err != nil {
		writeDBError(w, "update "+c.singular, err)
		return
	}
	c.respond(w, r, http.StatusOK, c.singular+" updated successfully", v)
}

// Destroy DELETE /api/{type}-verifications/{id}
func (c *VerificationController) Destroy(w http.ResponseWriter, r *http.Request) {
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

// Restore POST /api/{type}-verifications/{id}/restore
func (c *VerificationController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, c.singular, id, c.store.restore, c.live) {
		return
	}
	v, err := c.store.get(r.Context(), c.q, id)
	if err != nil {
		writeDBError(w, "restore "+c.singular, err)
		return
	}
	c.respond(w, r, http.StatusOK, c.singular+" restored successfully", v)
}

// ForceDelete DELETE /api/{type}-verifications/{id}/force
func (c *VerificationController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, c.singular, id, c.store.forceDelete, c.live)
	}
}

func (c *VerificationController) live(ctx context.Context, id int32) error {
	_, err := c.store.get(ctx, c.q, id)
	return err
}
