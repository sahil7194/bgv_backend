package controllers

import (
	"context"
	"net/http"
	"strings"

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

type employeeRefs struct{ companies, lots refCache }

func newEmployeeRefs() employeeRefs { return employeeRefs{companies: refCache{}, lots: refCache{}} }

// employee rows from every query share GetEmployeeByIDRow's layout, so they convert directly.
func (c *EmployeeController) toResource(ctx context.Context, refs employeeRefs, e db.GetEmployeeByIDRow) (resources.EmployeeResource, error) {
	res := resources.NewEmployeeResource(e)
	var err error
	if res.Company, err = refs.companies.get(ctx, e.CompanyID, companyName(c.q)); err != nil {
		return res, err
	}
	if res.Lot, err = refs.lots.opt(ctx, e.LotID, lotName(c.q)); err != nil {
		return res, err
	}
	return res, nil
}

func (c *EmployeeController) respond(w http.ResponseWriter, r *http.Request, status int, msg string, e db.GetEmployeeByIDRow) {
	res, err := c.toResource(r.Context(), newEmployeeRefs(), e)
	if err != nil {
		serverError(w, "employee resource", err)
		return
	}
	utils.Success(w, status, msg, res)
}

// checkLotCompany rejects a lot that belongs to a different company (checked on the stored row).
func checkLotCompany(ctx context.Context, q *db.Queries, e db.GetEmployeeByIDRow) error {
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

// Index GET /api/employees?search=&company_id=&lot_id=&is_active=&trashed=&page=&per_page=
func (c *EmployeeController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	p := db.ListEmployeesParams{
		Search:    lq.Text("search"),
		CompanyID: lq.Int4("company_id"),
		LotID:     lq.Int4("lot_id"),
		IsActive:  lq.Bool("is_active"),
		Trashed:   lq.Trashed(),
		Limit:     lq.Limit(),
		Offset:    lq.Offset(),
	}
	if lq.Invalid(w) {
		return
	}
	rows, err := c.q.ListEmployees(r.Context(), p)
	if err != nil {
		serverError(w, "list employees", err)
		return
	}
	total, err := c.q.CountEmployees(r.Context(), db.CountEmployeesParams{Search: p.Search, CompanyID: p.CompanyID, LotID: p.LotID, IsActive: p.IsActive, Trashed: p.Trashed})
	if err != nil {
		serverError(w, "count employees", err)
		return
	}
	refs := newEmployeeRefs()
	items := make([]resources.EmployeeResource, 0, len(rows))
	for _, row := range rows {
		res, err := c.toResource(r.Context(), refs, db.GetEmployeeByIDRow(row))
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
	if !decode(w, r, &req, func() map[string]string { return req.Validate(false) }) {
		return
	}
	hash, err := utils.HashPassword(*req.Password)
	if err != nil {
		serverError(w, "hash password", err)
		return
	}

	var e db.GetEmployeeByIDRow
	err = c.inTx(r.Context(), func(q *db.Queries) error {
		row, err := q.CreateEmployee(r.Context(), db.CreateEmployeeParams{
			FirstName:   *req.FirstName,
			LastName:    optText(req.LastName),
			Gender:      optText(req.Gender),
			DateOfBirth: optDate(req.DOB()),
			Email:       *req.Email,
			Mobile:      optText(req.MobileString()),
			Password:    hash,
			CompanyID:   req.CompanyID.Int32(),
			LotID:       optInt4(req.LotID),
		})
		if err != nil {
			return err
		}
		e = db.GetEmployeeByIDRow(row)
		if req.IsActive != nil && !*req.IsActive {
			e.IsActive = false
			if err := q.SetEmployeeActive(r.Context(), db.SetEmployeeActiveParams{ID: e.ID, IsActive: false}); err != nil {
				return err
			}
		}
		return checkLotCompany(r.Context(), q, e)
	})
	if err != nil {
		writeDBError(w, "create employee", err)
		return
	}
	c.respond(w, r, http.StatusCreated, "employee created successfully", e)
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
	c.respond(w, r, http.StatusOK, "employee fetched successfully", e)
}

// Update PUT|PATCH /api/employees/{id} — omitted fields keep their current value;
// password is only changed when provided.
func (c *EmployeeController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.EmployeeRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(true) }) {
		return
	}
	var hash string
	if req.Password != nil && *req.Password != "" {
		var err error
		if hash, err = utils.HashPassword(*req.Password); err != nil {
			serverError(w, "hash password", err)
			return
		}
	}

	var e db.GetEmployeeByIDRow
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		row, err := q.UpdateEmployee(r.Context(), db.UpdateEmployeeParams{
			ID:          id,
			FirstName:   optText(req.FirstName),
			LastName:    optText(req.LastName),
			Gender:      optText(req.Gender),
			DateOfBirth: optDate(req.DOB()),
			Email:       optText(req.Email),
			Mobile:      optText(req.MobileString()),
			CompanyID:   optInt4(req.CompanyID),
			LotID:       optInt4(req.LotID),
		})
		if err != nil {
			return err
		}
		e = db.GetEmployeeByIDRow(row)
		if hash != "" {
			if err := q.UpdateEmployeePassword(r.Context(), db.UpdateEmployeePasswordParams{ID: id, Password: hash}); err != nil {
				return err
			}
		}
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
