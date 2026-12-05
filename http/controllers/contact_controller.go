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

type ContactController struct {
	base
}

func NewContactController(pool *pgxpool.Pool, q *db.Queries) *ContactController {
	return &ContactController{base: newBase(pool, q)}
}

type contactRefs struct{ companies, types refCache }

func newContactRefs() contactRefs { return contactRefs{companies: refCache{}, types: refCache{}} }

func (c *ContactController) toResource(ctx context.Context, refs contactRefs, ct db.Contact) (resources.ContactResource, error) {
	res := resources.NewContactResource(ct)
	var err error
	if res.Company, err = refs.companies.get(ctx, ct.CompanyID, companyName(c.q)); err != nil {
		return res, err
	}
	if res.ContactType, err = refs.types.get(ctx, ct.ContactTypeID, contactTypeName(c.q)); err != nil {
		return res, err
	}
	return res, nil
}

func (c *ContactController) respond(w http.ResponseWriter, r *http.Request, status int, msg string, ct db.Contact) {
	res, err := c.toResource(r.Context(), newContactRefs(), ct)
	if err != nil {
		serverError(w, "contact resource", err)
		return
	}
	utils.Success(w, status, msg, res)
}

// Index GET /api/contacts?search=&company_id=&contact_type_id=&is_helpfull=&is_active=&trashed=&page=&per_page=
func (c *ContactController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	p := db.ListContactsParams{
		Search:        lq.Text("search"),
		CompanyID:     lq.Int4("company_id"),
		ContactTypeID: lq.Int4("contact_type_id"),
		IsHelpfull:    lq.Bool("is_helpfull"),
		IsActive:      lq.Bool("is_active"),
		Trashed:       lq.Trashed(),
		Limit:         lq.Limit(),
		Offset:        lq.Offset(),
	}
	if lq.Invalid(w) {
		return
	}
	rows, err := c.q.ListContacts(r.Context(), p)
	if err != nil {
		serverError(w, "list contacts", err)
		return
	}
	total, err := c.q.CountContacts(r.Context(), db.CountContactsParams{
		Search: p.Search, CompanyID: p.CompanyID, ContactTypeID: p.ContactTypeID, IsHelpfull: p.IsHelpfull, IsActive: p.IsActive, Trashed: p.Trashed,
	})
	if err != nil {
		serverError(w, "count contacts", err)
		return
	}
	refs := newContactRefs()
	items := make([]resources.ContactResource, 0, len(rows))
	for _, row := range rows {
		res, err := c.toResource(r.Context(), refs, row)
		if err != nil {
			serverError(w, "list contacts", err)
			return
		}
		items = append(items, res)
	}
	utils.Paginated(w, "contacts fetched successfully", items, lq.Meta(total))
}

// Store POST /api/contacts
func (c *ContactController) Store(w http.ResponseWriter, r *http.Request) {
	var req requests.ContactRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(false) }) {
		return
	}
	var ct db.Contact
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		ct, err = q.CreateContact(r.Context(), db.CreateContactParams{
			Name:          *req.Name,
			Email:         optText(req.Email),
			CompanyID:     req.CompanyID.Int32(),
			ContactTypeID: req.ContactTypeID.Int32(),
			IsHelpfull:    req.IsHelpfull != nil && *req.IsHelpfull,
		})
		if err != nil {
			return err
		}
		if req.IsActive != nil && !*req.IsActive {
			ct.IsActive = false
			return q.SetContactActive(r.Context(), db.SetContactActiveParams{ID: ct.ID, IsActive: false})
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "create contact", err)
		return
	}
	c.respond(w, r, http.StatusCreated, "contact created successfully", ct)
}

// Show GET /api/contacts/{id}
func (c *ContactController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ct, err := c.q.GetContactByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "show contact", err)
		return
	}
	c.respond(w, r, http.StatusOK, "contact fetched successfully", ct)
}

// Update PUT|PATCH /api/contacts/{id} — omitted fields keep their current value.
func (c *ContactController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.ContactRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(true) }) {
		return
	}
	var ct db.Contact
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		var err error
		ct, err = q.UpdateContact(r.Context(), db.UpdateContactParams{
			ID:            id,
			Name:          optText(req.Name),
			Email:         optText(req.Email),
			CompanyID:     optInt4(req.CompanyID),
			ContactTypeID: optInt4(req.ContactTypeID),
			IsHelpfull:    optBool(req.IsHelpfull),
		})
		if err != nil {
			return err
		}
		if req.IsActive != nil && *req.IsActive != ct.IsActive {
			ct.IsActive = *req.IsActive
			return q.SetContactActive(r.Context(), db.SetContactActiveParams{ID: id, IsActive: *req.IsActive})
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "update contact", err)
		return
	}
	c.respond(w, r, http.StatusOK, "contact updated successfully", ct)
}

// Destroy DELETE /api/contacts/{id}
func (c *ContactController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := c.q.GetContactByID(r.Context(), id); err != nil {
		writeDBError(w, "delete contact", err)
		return
	}
	if err := c.q.DeleteContact(r.Context(), id); err != nil {
		writeDeleteError(w, "delete contact", err)
		return
	}
	utils.Success(w, http.StatusOK, "contact deleted successfully", nil)
}

// Restore POST /api/contacts/{id}/restore
func (c *ContactController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, "contact", id, (*db.Queries).RestoreContact, liveCheck(c.q.GetContactByID)) {
		return
	}
	row, err := c.q.GetContactByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "restore contact", err)
		return
	}
	c.respond(w, r, http.StatusOK, "contact restored successfully", row)
}

// ForceDelete DELETE /api/contacts/{id}/force
func (c *ContactController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, "contact", id, (*db.Queries).ForceDeleteContact, liveCheck(c.q.GetContactByID))
	}
}
