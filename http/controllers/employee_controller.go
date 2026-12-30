package controllers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

type EmployeeController struct {
	base
}

func NewEmployeeController(pool *pgxpool.Pool, q *db.Queries) *EmployeeController {
	return &EmployeeController{base: newBase(pool, q)}
}

type employeeRefs struct{ companies, lots, statuses refCache }

func newEmployeeRefs() employeeRefs {
	return employeeRefs{companies: refCache{}, lots: refCache{}, statuses: refCache{}}
}

func (c *EmployeeController) toResource(ctx context.Context, refs employeeRefs, e db.Employee) (resources.EmployeeResource, error) {
	res := resources.NewEmployeeResource(e)
	var err error
	if res.Company, err = refs.companies.get(ctx, e.CompanyID, companyName(c.q)); err != nil {
		return res, err
	}
	if res.Lot, err = refs.lots.opt(ctx, e.LotID, lotName(c.q)); err != nil {
		return res, err
	}
	if res.VerificationStatus, err = refs.statuses.opt(ctx, e.VerificationStatusID, verificationStatusName(c.q)); err != nil {
		return res, err
	}
	return res, nil
}

func (c *EmployeeController) respond(w http.ResponseWriter, r *http.Request, status int, msg string, e db.Employee) {
	res, err := c.toResource(r.Context(), newEmployeeRefs(), e)
	if err != nil {
		serverError(w, "employee resource", err)
		return
	}
	utils.Success(w, status, msg, res)
}

// checkLotCompany rejects a lot that belongs to a different company (checked on the stored row).
func checkLotCompany(ctx context.Context, q *db.Queries, e db.Employee) error {
	if !e.LotID.Valid {
		return nil
	}
	lot, err := q.GetLotByID(ctx, e.LotID.Int32)
	if err != nil {
		return err
	}
	if lot.CompanyID != e.CompanyID {
		return fieldErrors{"lot_id": "lot does not belong to the selected company"}
	}
	return nil
}

// Index GET /api/employees?search=&company_id=&lot_id=&verification_status_id=&is_active=&check_status=&trashed=&page=&per_page=
// check_status is the overall verification status (see checkStatuses), e.g. in_progress.
func (c *EmployeeController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	var checkRankParam pgtype.Int4
	if v := r.URL.Query().Get("check_status"); v != "" {
		if rank, ok := checkRank(v); ok {
			checkRankParam = pgtype.Int4{Int32: rank, Valid: true}
		} else {
			lq.errs["check_status"] = "check_status must be one of " + strings.Join(checkStatuses, ", ")
		}
	}
	p := db.ListEmployeesParams{
		Search:               lq.Text("search"),
		CompanyID:            lq.Int4("company_id"),
		LotID:                lq.Int4("lot_id"),
		VerificationStatusID: lq.Int4("verification_status_id"),
		IsActive:             lq.Bool("is_active"),
		CheckRank:            checkRankParam,
		Trashed:              lq.Trashed(),
		Limit:                lq.Limit(),
		Offset:               lq.Offset(),
	}
	if lq.Invalid(w) {
		return
	}
	lotIDs, ok := scopeFilter(w, r, &p.CompanyID, p.LotID)
	if !ok {
		return
	}
	p.LotIds = lotIDs
	rows, err := c.q.ListEmployees(r.Context(), p)
	if err != nil {
		serverError(w, "list employees", err)
		return
	}
	total, err := c.q.CountEmployees(r.Context(), db.CountEmployeesParams{Search: p.Search, CompanyID: p.CompanyID, LotID: p.LotID, VerificationStatusID: p.VerificationStatusID, IsActive: p.IsActive, CheckRank: p.CheckRank, Trashed: p.Trashed, LotIds: p.LotIds})
	if err != nil {
		serverError(w, "count employees", err)
		return
	}
	refs := newEmployeeRefs()
	items := make([]resources.EmployeeResource, 0, len(rows))
	for _, row := range rows {
		res, err := c.toResource(r.Context(), refs, row)
		if err != nil {
			serverError(w, "list employees", err)
			return
		}
		items = append(items, res)
	}
	utils.Paginated(w, "employees fetched successfully", items, lq.Meta(total))
}

// Store POST /api/employees
func (c *EmployeeController) Store(w http.ResponseWriter, r *http.Request) {
	var req requests.EmployeeRequest
	if !decode(w, r, &req, func() map[string]string { return clientEmployeeDefaults(r, &req, req.Validate) }) {
		return
	}
	if s := clientScope(r); s != nil && req.CompanyID.Int32() != s.CompanyID {
		utils.Error(w, http.StatusForbidden, "you can only add employees to your own company")
		return
	}
	var e db.Employee
	var created map[string]int
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		status, err := employeeStatus(r.Context(), q)
		if err != nil {
			return err
		}
		row, err := q.CreateEmployee(r.Context(), db.CreateEmployeeParams{
			FirstName:            *req.FirstName,
			LastName:             optText(req.LastName),
			Gender:               optText(req.Gender),
			DateOfBirth:          optDate(req.DOB()),
			Email:                *req.Email,
			Mobile:               optText(req.MobileString()),
			CompanyID:            req.CompanyID.Int32(),
			LotID:                optInt4(req.LotID),
			VerificationStatusID: status,
		})
		if err != nil {
			return err
		}
		e = row
		if req.IsActive != nil && !*req.IsActive {
			e.IsActive = false
			if err := q.SetEmployeeActive(r.Context(), db.SetEmployeeActiveParams{ID: e.ID, IsActive: false}); err != nil {
				return err
			}
		}
		if err := checkLotCompany(r.Context(), q, e); err != nil {
			return err
		}
		// Add the checks the lot is set up for (settings.verifications).
		created, err = createLotChecks(r.Context(), q, e)
		return err
	})
	if errors.Is(err, errNoInitialEmployeeStatus) {
		serverError(w, "create employee", err)
		return
	}
	if err != nil {
		writeDBError(w, "create employee", err)
		return
	}
	res, err := c.toResource(r.Context(), newEmployeeRefs(), e)
	if err != nil {
		serverError(w, "employee resource", err)
		return
	}
	if len(created) > 0 {
		res.VerificationsCreated = created
	}
	utils.Success(w, http.StatusCreated, "employee created successfully", res)
}

// Show GET /api/employees/{id}
func (c *EmployeeController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	e, err := c.q.GetEmployeeByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "show employee", err)
		return
	}
	if !inClientScope(r, e) {
		utils.Error(w, http.StatusNotFound, "record not found")
		return
	}
	c.respond(w, r, http.StatusOK, "employee fetched successfully", e)
}

// Update PUT|PATCH /api/employees/{id} — omitted fields keep their current value.
func (c *EmployeeController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.EmployeeRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(true) }) {
		return
	}
	var e db.Employee
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		if req.VerificationStatusID != nil {
			if err := checkStatusType(r.Context(), q, req.VerificationStatusID.Int32(), statusTypeEmployee, "verification_status_id"); err != nil {
				return err
			}
			if err := keepCreatedUntilSubmit(r.Context(), q, id, req.VerificationStatusID.Int32()); err != nil {
				return err
			}
		}
		row, err := q.UpdateEmployee(r.Context(), db.UpdateEmployeeParams{
			ID:                   id,
			FirstName:            optText(req.FirstName),
			LastName:             optText(req.LastName),
			Gender:               optText(req.Gender),
			DateOfBirth:          optDate(req.DOB()),
			Email:                optText(req.Email),
			Mobile:               optText(req.MobileString()),
			CompanyID:            optInt4(req.CompanyID),
			LotID:                optInt4(req.LotID),
			VerificationStatusID: optInt4(req.VerificationStatusID),
		})
		if err != nil {
			return err
		}
		e = row
		if req.IsActive != nil && *req.IsActive != e.IsActive {
			e.IsActive = *req.IsActive
			if err := q.SetEmployeeActive(r.Context(), db.SetEmployeeActiveParams{ID: id, IsActive: *req.IsActive}); err != nil {
				return err
			}
		}
		return checkLotCompany(r.Context(), q, e)
	})
	if err != nil {
		writeDBError(w, "update employee", err)
		return
	}
	c.respond(w, r, http.StatusOK, "employee updated successfully", e)
}

// Destroy DELETE /api/employees/{id}
func (c *EmployeeController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := c.q.GetEmployeeByID(r.Context(), id); err != nil {
		writeDBError(w, "delete employee", err)
		return
	}
	if err := c.q.DeleteEmployee(r.Context(), id); err != nil {
		writeDeleteError(w, "delete employee", err)
		return
	}
	utils.Success(w, http.StatusOK, "employee deleted successfully", nil)
}

// Restore POST /api/employees/{id}/restore
func (c *EmployeeController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, "employee", id, (*db.Queries).RestoreEmployee, liveCheck(c.q.GetEmployeeByID)) {
		return
	}
	row, err := c.q.GetEmployeeByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "restore employee", err)
		return
	}
	c.respond(w, r, http.StatusOK, "employee restored successfully", row)
}

// ForceDelete DELETE /api/employees/{id}/force
func (c *EmployeeController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, "employee", id, (*db.Queries).ForceDeleteEmployee, liveCheck(c.q.GetEmployeeByID))
	}
}

// errNoInitialEmployeeStatus: the "Created" employee status is missing, so a
// new employee can't be added (they would never reach the invite list).
var errNoInitialEmployeeStatus = errors.New(`employee status "Created" is not set up: run make dbSeedMaster`)

// employeeStatus is the status every new employee starts in, from any client
// (console or client portal): the initial employee status, "Created". A
// verification_status_id in the create body is ignored. The employee stays in
// it, and in the candidate invite list, until they submit the invite form.
func employeeStatus(ctx context.Context, q *db.Queries) (pgtype.Int4, error) {
	id, err := q.GetInitialEmployeeStatus(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.Int4{}, errNoInitialEmployeeStatus
	}
	if err != nil {
		return pgtype.Int4{}, err
	}
	return pgtype.Int4{Int32: id, Valid: true}, nil
}

// keepCreatedUntilSubmit refuses to move an employee out of "Created" by hand:
// only submitting the invite form does that (it sets "Submitted").
func keepCreatedUntilSubmit(ctx context.Context, q *db.Queries, employeeID, requested int32) error {
	created, err := q.GetInitialEmployeeStatus(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	e, err := q.GetEmployeeByID(ctx, employeeID)
	if err != nil {
		return err
	}
	if e.VerificationStatusID.Valid && e.VerificationStatusID.Int32 == created && requested != created {
		return fieldErrors{"verification_status_id": "the employee stays Created until they submit the invite form"}
	}
	return nil
}

// employeeName is a lookup used for nested {id, name} relations.
func employeeName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		e, err := q.GetEmployeeByIDWithTrashed(ctx, id)
		name := e.FirstName
		if e.LastName.Valid {
			name = strings.TrimSpace(name + " " + e.LastName.String)
		}
		return name, err
	}
}

// clientEmployeeDefaults fills a client's new employee before validation: their
// own company when company_id is left out, and a lot_id that must be one of
// their lots. The status is always Created (see employeeStatus).
func clientEmployeeDefaults(r *http.Request, req *requests.EmployeeRequest, validate func(bool) requests.Errors) map[string]string {
	s := clientScope(r)
	if s == nil {
		return validate(false)
	}
	if req.CompanyID == nil {
		id := requests.ID(s.CompanyID)
		req.CompanyID = &id
	}
	req.VerificationStatusID = nil
	errs := validate(false)
	switch {
	case req.LotID == nil:
		errs["lot_id"] = "lot_id is required"
	case !s.HasLot(req.LotID.Int32()):
		errs["lot_id"] = "selected lot_id does not exist"
	}
	return errs
}
