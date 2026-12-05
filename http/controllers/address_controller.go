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

type AddressController struct {
	base
}

func NewAddressController(pool *pgxpool.Pool, q *db.Queries) *AddressController {
	return &AddressController{base: newBase(pool, q)}
}

// ---------- shared address helpers (also used by companies) ----------

type addressRefs struct {
	types, countries, states, districts, talukas refCache
}

func newAddressRefs() addressRefs {
	return addressRefs{types: refCache{}, countries: refCache{}, states: refCache{}, districts: refCache{}, talukas: refCache{}}
}

func addressResource(ctx context.Context, q *db.Queries, refs addressRefs, a db.Address) (resources.AddressResource, error) {
	res := resources.NewAddressResource(a)
	var err error
	if res.AddressType, err = refs.types.get(ctx, a.AddressTypeID, addressTypeName(q)); err != nil {
		return res, err
	}
	if res.Country, err = refs.countries.opt(ctx, a.CountryID, countryName(q)); err != nil {
		return res, err
	}
	if res.State, err = refs.states.opt(ctx, a.StateID, stateName(q)); err != nil {
		return res, err
	}
	if res.District, err = refs.districts.opt(ctx, a.DistrictID, districtName(q)); err != nil {
		return res, err
	}
	if res.Taluka, err = refs.talukas.opt(ctx, a.TalukaID, talukaName(q)); err != nil {
		return res, err
	}
	return res, nil
}

// createAddress inserts an address (inside the caller's transaction) and
// checks that state/district/taluka belong to the chosen parents.
func createAddress(ctx context.Context, q *db.Queries, req *requests.AddressRequest, prefix string) (db.Address, error) {
	a, err := q.CreateAddress(ctx, db.CreateAddressParams{
		AddressTypeID: req.AddressTypeID.Int32(),
		LineOne:       *req.LineOne,
		LineTwo:       optText(req.LineTwo),
		PinCode:       optText(req.PinCode),
		CountryID:     optInt4(req.CountryID),
		StateID:       optInt4(req.StateID),
		DistrictID:    optInt4(req.DistrictID),
		TalukaID:      optInt4(req.TalukaID),
	})
	if err != nil {
		return a, err
	}
	if req.IsActive != nil && !*req.IsActive {
		a.IsActive = false
		if err := q.SetAddressActive(ctx, db.SetAddressActiveParams{ID: a.ID, IsActive: false}); err != nil {
			return a, err
		}
	}
	return a, checkAddressHierarchy(ctx, q, a, prefix)
}

// updateAddress applies a partial update (omitted fields are kept).
func updateAddress(ctx context.Context, q *db.Queries, id int32, req *requests.AddressRequest, prefix string) (db.Address, error) {
	a, err := q.UpdateAddress(ctx, db.UpdateAddressParams{
		ID:            id,
		AddressTypeID: optInt4(req.AddressTypeID),
		LineOne:       optText(req.LineOne),
		LineTwo:       optText(req.LineTwo),
		PinCode:       optText(req.PinCode),
		CountryID:     optInt4(req.CountryID),
		StateID:       optInt4(req.StateID),
		DistrictID:    optInt4(req.DistrictID),
		TalukaID:      optInt4(req.TalukaID),
	})
	if err != nil {
		return a, err
	}
	if req.IsActive != nil && *req.IsActive != a.IsActive {
		a.IsActive = *req.IsActive
		if err := q.SetAddressActive(ctx, db.SetAddressActiveParams{ID: id, IsActive: *req.IsActive}); err != nil {
			return a, err
		}
	}
	return a, checkAddressHierarchy(ctx, q, a, prefix)
}

// checkAddressHierarchy rejects e.g. a state that is not in the selected country.
// It runs on the stored row, so partial updates are checked against final values.
func checkAddressHierarchy(ctx context.Context, q *db.Queries, a db.Address, prefix string) error {
	errs := fieldErrors{}
	if a.StateID.Valid && a.CountryID.Valid {
		s, err := q.GetStateByID(ctx, a.StateID.Int32)
		if err != nil {
			return err
		}
		if s.CountryID != a.CountryID.Int32 {
			errs[prefix+"state_id"] = "state does not belong to the selected country"
		}
	}
	if a.DistrictID.Valid && a.StateID.Valid {
		d, err := q.GetDistrictByID(ctx, a.DistrictID.Int32)
		if err != nil {
			return err
		}
		if d.StateID != a.StateID.Int32 {
			errs[prefix+"district_id"] = "district does not belong to the selected state"
		}
	}
	if a.TalukaID.Valid && a.DistrictID.Valid {
		t, err := q.GetTalukaByID(ctx, a.TalukaID.Int32)
		if err != nil {
			return err
		}
		if t.DistrictID != a.DistrictID.Int32 {
			errs[prefix+"taluka_id"] = "taluka does not belong to the selected district"
		}
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

func (c *AddressController) respond(w http.ResponseWriter, r *http.Request, status int, msg string, a db.Address) {
	res, err := addressResource(r.Context(), c.q, newAddressRefs(), a)
	if err != nil {
		serverError(w, "address resource", err)
		return
	}
	utils.Success(w, status, msg, res)
}

// ---------- handlers ----------

// Index GET /api/addresses?search=&address_type_id=&country_id=&state_id=&district_id=&taluka_id=&is_active=&trashed=
func (c *AddressController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	p := db.ListAddressesParams{
		Search:        lq.Text("search"),
		AddressTypeID: lq.Int4("address_type_id"),
		CountryID:     lq.Int4("country_id"),
		StateID:       lq.Int4("state_id"),
		DistrictID:    lq.Int4("district_id"),
		TalukaID:      lq.Int4("taluka_id"),
		IsActive:      lq.Bool("is_active"),
		Trashed:       lq.Trashed(),
		Limit:         lq.Limit(),
		Offset:        lq.Offset(),
	}
	if lq.Invalid(w) {
		return
	}

	rows, err := c.q.ListAddresses(r.Context(), p)
	if err != nil {
		serverError(w, "list addresses", err)
		return
	}
	total, err := c.q.CountAddresses(r.Context(), db.CountAddressesParams{
		Search: p.Search, AddressTypeID: p.AddressTypeID, CountryID: p.CountryID, StateID: p.StateID,
		DistrictID: p.DistrictID, TalukaID: p.TalukaID, IsActive: p.IsActive, Trashed: p.Trashed,
	})
	if err != nil {
		serverError(w, "count addresses", err)
		return
	}

	refs := newAddressRefs()
	items := make([]resources.AddressResource, 0, len(rows))
	for _, row := range rows {
		res, err := addressResource(r.Context(), c.q, refs, row)
		if err != nil {
			serverError(w, "list addresses", err)
			return
		}
		items = append(items, res)
	}
	utils.Paginated(w, "addresses fetched successfully", items, lq.Meta(total))
}

// Store POST /api/addresses
func (c *AddressController) Store(w http.ResponseWriter, r *http.Request) {
	var req requests.AddressRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(false) }) {
		return
	}
	var a db.Address
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		a, err = createAddress(r.Context(), q, &req, "")
		return err
	})
	if err != nil {
		writeDBError(w, "create address", err)
		return
	}
	c.respond(w, r, http.StatusCreated, "address created successfully", a)
}

// Show GET /api/addresses/{id}
func (c *AddressController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	a, err := c.q.GetAddressByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "show address", err)
		return
	}
	c.respond(w, r, http.StatusOK, "address fetched successfully", a)
}

// Update PUT|PATCH /api/addresses/{id} — omitted fields keep their current value.
func (c *AddressController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.AddressRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(true) }) {
		return
	}
	var a db.Address
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		a, err = updateAddress(r.Context(), q, id, &req, "")
		return err
	})
	if err != nil {
		writeDBError(w, "update address", err)
		return
	}
	c.respond(w, r, http.StatusOK, "address updated successfully", a)
}

// Destroy DELETE /api/addresses/{id}
func (c *AddressController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := c.q.GetAddressByID(r.Context(), id); err != nil {
		writeDBError(w, "delete address", err)
		return
	}
	if err := c.q.DeleteAddress(r.Context(), id); err != nil {
		writeDeleteError(w, "delete address", err)
		return
	}
	utils.Success(w, http.StatusOK, "address deleted successfully", nil)
}

// Restore POST /api/addresses/{id}/restore
func (c *AddressController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, "address", id, (*db.Queries).RestoreAddress, liveCheck(c.q.GetAddressByID)) {
		return
	}
	row, err := c.q.GetAddressByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "restore address", err)
		return
	}
	c.respond(w, r, http.StatusOK, "address restored successfully", row)
}

// ForceDelete DELETE /api/addresses/{id}/force
func (c *AddressController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, "address", id, (*db.Queries).ForceDeleteAddress, liveCheck(c.q.GetAddressByID))
	}
}
