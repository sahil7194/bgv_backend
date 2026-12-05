package controllers

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

type CompanyController struct {
	base
}

func NewCompanyController(pool *pgxpool.Pool, q *db.Queries) *CompanyController {
	return &CompanyController{base: newBase(pool, q)}
}

func (c *CompanyController) detail(ctx context.Context, co db.Company) (resources.CompanyDetailResource, error) {
	res := resources.CompanyDetailResource{CompanyResource: resources.NewCompanyResource(co)}
	refs := newAddressRefs()
	load := func(id pgtype.Int4) (*resources.AddressResource, error) {
		if !id.Valid {
			return nil, nil
		}
		a, err := c.q.GetAddressByID(ctx, id.Int32)
		if err != nil {
			return nil, err
		}
		ar, err := addressResource(ctx, c.q, refs, a)
		return &ar, err
	}
	var err error
	if res.RegisteredAddress, err = load(co.RegisteredAddressID); err != nil {
		return res, err
	}
	if res.CorporateAddress, err = load(co.CorporateAddressID); err != nil {
		return res, err
	}
	return res, nil
}

func (c *CompanyController) respond(w http.ResponseWriter, r *http.Request, status int, msg string, co db.Company) {
	res, err := c.detail(r.Context(), co)
	if err != nil {
		serverError(w, "company resource", err)
		return
	}
	utils.Success(w, status, msg, res)
}

// saveAddress updates the company's existing address, or inserts a new one.
func saveAddress(ctx context.Context, q *db.Queries, current pgtype.Int4, req *requests.AddressRequest, prefix string) (pgtype.Int4, error) {
	if req == nil {
		return pgtype.Int4{}, nil
	}
	if current.Valid {
		_, err := updateAddress(ctx, q, current.Int32, req, prefix)
		return pgtype.Int4{}, err // id unchanged
	}
	if errs := requests.ValidateNewAddress(req, prefix); len(errs) > 0 {
		return pgtype.Int4{}, fieldErrors(errs)
	}
	a, err := createAddress(ctx, q, req, prefix)
	return pgtype.Int4{Int32: a.ID, Valid: true}, err
}

// Index GET /api/companies?search=&is_active=&trashed=&page=&per_page=
func (c *CompanyController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	p := db.ListCompaniesParams{Search: lq.Text("search"), IsActive: lq.Bool("is_active"), Trashed: lq.Trashed(), Limit: lq.Limit(), Offset: lq.Offset()}
	if lq.Invalid(w) {
		return
	}
	rows, err := c.q.ListCompanies(r.Context(), p)
	if err != nil {
		serverError(w, "list companies", err)
		return
	}
	total, err := c.q.CountCompanies(r.Context(), db.CountCompaniesParams{Search: p.Search, IsActive: p.IsActive, Trashed: p.Trashed})
	if err != nil {
		serverError(w, "count companies", err)
		return
	}
	utils.Paginated(w, "companies fetched successfully", mapSlice(rows, resources.NewCompanyResource), lq.Meta(total))
}

// Store POST /api/companies — creates the company and its nested addresses atomically.
func (c *CompanyController) Store(w http.ResponseWriter, r *http.Request) {
	var req requests.CompanyRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(false) }) {
		return
	}

	var co db.Company
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		regID, err := saveAddress(r.Context(), q, pgtype.Int4{}, req.RegisteredAddress, "registered_address.")
		if err != nil {
			return err
		}
		corpID, err := saveAddress(r.Context(), q, pgtype.Int4{}, req.CorporateAddress, "corporate_address.")
		if err != nil {
			return err
		}
		co, err = q.CreateCompany(r.Context(), db.CreateCompanyParams{
			Name:                *req.Name,
			OfficialName:        optText(req.OfficialName),
			Website:             optText(req.Website),
			RegisteredAddressID: regID,
			CorporateAddressID:  corpID,
		})
		if err != nil {
			return err
		}
		if req.IsActive != nil && !*req.IsActive {
			co.IsActive = false
			return q.SetCompanyActive(r.Context(), db.SetCompanyActiveParams{ID: co.ID, IsActive: false})
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "create company", err)
		return
	}
	c.respond(w, r, http.StatusCreated, "company created successfully", co)
}

// Show GET /api/companies/{id}
func (c *CompanyController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	co, err := c.q.GetCompanyByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "show company", err)
		return
	}
	c.respond(w, r, http.StatusOK, "company fetched successfully", co)
}

// Update PUT|PATCH /api/companies/{id} — omitted fields keep their current value.
// A nested address updates the existing one, or is created if the company has none.
func (c *CompanyController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.CompanyRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(true) }) {
		return
	}

	var co db.Company
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		current, err := q.GetCompanyByID(r.Context(), id)
		if err != nil {
			return err
		}
		regID, err := saveAddress(r.Context(), q, current.RegisteredAddressID, req.RegisteredAddress, "registered_address.")
		if err != nil {
			return err
		}
		corpID, err := saveAddress(r.Context(), q, current.CorporateAddressID, req.CorporateAddress, "corporate_address.")
		if err != nil {
			return err
		}
		co, err = q.UpdateCompany(r.Context(), db.UpdateCompanyParams{
			ID:                  id,
			Name:                optText(req.Name),
			OfficialName:        optText(req.OfficialName),
			Website:             optText(req.Website),
			RegisteredAddressID: regID,
			CorporateAddressID:  corpID,
		})
		if err != nil {
			return err
		}
		if req.IsActive != nil && *req.IsActive != co.IsActive {
			co.IsActive = *req.IsActive
			return q.SetCompanyActive(r.Context(), db.SetCompanyActiveParams{ID: id, IsActive: *req.IsActive})
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "update company", err)
		return
	}
	c.respond(w, r, http.StatusOK, "company updated successfully", co)
}

// Destroy DELETE /api/companies/{id} — also removes the company's addresses.
func (c *CompanyController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		co, err := q.GetCompanyByID(r.Context(), id)
		if err != nil {
			return err
		}
		if err := q.DeleteCompany(r.Context(), id); err != nil {
			return err
		}
		for _, addrID := range []pgtype.Int4{co.RegisteredAddressID, co.CorporateAddressID} {
			if addrID.Valid {
				if err := q.DeleteAddress(r.Context(), addrID.Int32); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		writeDeleteError(w, "delete company", err)
		return
	}
	utils.Success(w, http.StatusOK, "company deleted successfully", nil)
}

// Restore POST /api/companies/{id}/restore — also restores the company's addresses.
func (c *CompanyController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, "company", id, restoreCompany, liveCheck(c.q.GetCompanyByID)) {
		return
	}
	co, err := c.q.GetCompanyByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "restore company", err)
		return
	}
	c.respond(w, r, http.StatusOK, "company restored successfully", co)
}

// ForceDelete DELETE /api/companies/{id}/force — also removes the company's addresses.
func (c *CompanyController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, "company", id, forceDeleteCompany, liveCheck(c.q.GetCompanyByID))
	}
}

// restoreCompany restores the addresses first: the company row points at them.
func restoreCompany(q *db.Queries, ctx context.Context, id int32) (int64, error) {
	co, err := q.GetCompanyByIDWithTrashed(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !co.DeletedAt.Valid) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	for _, addrID := range []pgtype.Int4{co.RegisteredAddressID, co.CorporateAddressID} {
		if addrID.Valid {
			if _, err := q.RestoreAddress(ctx, addrID.Int32); err != nil {
				return 0, err
			}
		}
	}
	return q.RestoreCompany(ctx, id)
}

// forceDeleteCompany deletes the company, then the addresses it pointed at.
func forceDeleteCompany(q *db.Queries, ctx context.Context, id int32) (int64, error) {
	co, err := q.GetCompanyByIDWithTrashed(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	n, err := q.ForceDeleteCompany(ctx, id)
	if err != nil || n == 0 {
		return n, err
	}
	for _, addrID := range []pgtype.Int4{co.RegisteredAddressID, co.CorporateAddressID} {
		if addrID.Valid {
			if _, err := q.ForceDeleteAddress(ctx, addrID.Int32); err != nil {
				return 0, err
			}
		}
	}
	return n, nil
}

// companyName is a lookup used for nested {id, name} relations.
func companyName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		co, err := q.GetCompanyByIDWithTrashed(ctx, id)
		return co.Name, err
	}
}
