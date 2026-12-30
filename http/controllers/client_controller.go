package controllers

// Staff management of client portal logins: /api/clients.

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

type ClientController struct{ base }

func NewClientController(pool *pgxpool.Pool, q *db.Queries) *ClientController {
	return &ClientController{base: newBase(pool, q)}
}

// clientResource is a client as the API returns it (never the password).
type clientResource struct {
	ID          int32              `json:"id"`
	FirstName   string             `json:"first_name"`
	LastName    *string            `json:"last_name"`
	Email       string             `json:"email"`
	Mobile      *string            `json:"mobile"`
	IsActive    bool               `json:"is_active"`
	Company     *resources.IDName  `json:"company"`
	Lots        []resources.IDName `json:"lots"`
	LastLoginAt *string            `json:"last_login_at"`
	CreatedAt   string             `json:"created_at"`
	UpdatedAt   string             `json:"updated_at"`
	DeletedAt   *string            `json:"deleted_at"`
}

func clientToResource(ctx context.Context, q *db.Queries, companies refCache, c db.GetClientByIDRow) (clientResource, error) {
	res := clientResource{
		ID:          c.ID,
		FirstName:   c.FirstName,
		LastName:    resources.Text(c.LastName),
		Email:       c.Email,
		Mobile:      resources.Text(c.Mobile),
		IsActive:    c.IsActive,
		LastLoginAt: resources.NullableTimestamp(c.LastLoginAt),
		CreatedAt:   resources.Timestamp(c.CreatedAt),
		UpdatedAt:   resources.Timestamp(c.UpdatedAt),
		DeletedAt:   resources.NullableTimestamp(c.DeletedAt),
		Lots:        []resources.IDName{},
	}
	var err error
	if res.Company, err = companies.get(ctx, c.CompanyID, companyName(q)); err != nil {
		return res, err
	}
	lots, err := q.ListClientLots(ctx, c.ID)
	if err != nil {
		return res, err
	}
	for _, l := range lots {
		res.Lots = append(res.Lots, resources.IDName{ID: l.ID, Name: l.Name})
	}
	return res, nil
}

func (c *ClientController) respond(w http.ResponseWriter, r *http.Request, status int, msg string, row db.GetClientByIDRow) {
	res, err := clientToResource(r.Context(), c.q, refCache{}, row)
	if err != nil {
		serverError(w, "client resource", err)
		return
	}
	utils.Success(w, status, msg, res)
}

// checkClient validates what needs the database, so a form gets every field error
// at once: the email is free, the company is live and every lot is a live lot of
// that company. selfID is the client being updated (0 on create).
func checkClient(ctx context.Context, q *db.Queries, selfID, companyID int32, req *requests.ClientRequest) error {
	errs := fieldErrors{}
	if req.Email != nil {
		other, err := q.GetClientByEmailForAuth(ctx, *req.Email)
		switch {
		case err == nil && other.ID != selfID:
			errs["email"] = "email has already been taken"
		case err != nil && !errors.Is(err, pgx.ErrNoRows):
			return err
		}
	}
	companyOK := true
	if req.CompanyID != nil {
		_, err := q.GetCompanyByID(ctx, companyID)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			companyOK = false
			errs["company_id"] = "selected company_id does not exist"
		case err != nil:
			return err
		}
	}
	if companyOK && req.LotIDs != nil {
		want := idsToInt32(*req.LotIDs)
		lots, err := q.ListLotsByIDs(ctx, want)
		if err != nil {
			return err
		}
		lotCompany := make(map[int32]int32, len(lots))
		for _, l := range lots {
			lotCompany[l.ID] = l.CompanyID
		}
		for _, id := range want {
			if owner, ok := lotCompany[id]; !ok {
				errs["lot_ids"] = fmt.Sprintf("lot %d does not exist", id)
				break
			} else if owner != companyID {
				errs["lot_ids"] = fmt.Sprintf("lot %d does not belong to this company", id)
				break
			}
		}
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

// setClientLots replaces a client's lots, already validated by checkClient.
func setClientLots(ctx context.Context, q *db.Queries, clientID int32, ids []requests.ID) error {
	if err := q.DeleteClientLots(ctx, clientID); err != nil {
		return err
	}
	for _, id := range ids {
		if err := q.AddClientLot(ctx, db.AddClientLotParams{ClientID: clientID, LotID: id.Int32()}); err != nil {
			return err
		}
	}
	return nil
}

// idsToInt32 never returns nil: a nil slice reaches Postgres as NULL.
func idsToInt32(ids []requests.ID) []int32 {
	out := make([]int32, len(ids))
	for i, id := range ids {
		out[i] = id.Int32()
	}
	return out
}

// writeClientSaveError is writeDBError, but an email taken by a request running
// at the same time (past checkClient) is the same 422 checkClient gives.
func writeClientSaveError(w http.ResponseWriter, op string, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "clients_email_key" {
		err = fieldErrors{"email": "email has already been taken"}
	}
	writeDBError(w, op, err)
}

// Index GET /api/clients?search=&company_id=&lot_id=&is_active=&trashed=&page=&per_page=
func (c *ClientController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	p := db.ListClientsParams{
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
	rows, err := c.q.ListClients(r.Context(), p)
	if err != nil {
		serverError(w, "list clients", err)
		return
	}
	total, err := c.q.CountClients(r.Context(), db.CountClientsParams{Search: p.Search, CompanyID: p.CompanyID, LotID: p.LotID, IsActive: p.IsActive, Trashed: p.Trashed})
	if err != nil {
		serverError(w, "count clients", err)
		return
	}
	companies := refCache{}
	items := make([]clientResource, 0, len(rows))
	for _, row := range rows {
		res, err := clientToResource(r.Context(), c.q, companies, db.GetClientByIDRow(row))
		if err != nil {
			serverError(w, "list clients", err)
			return
		}
		items = append(items, res)
	}
	utils.Paginated(w, "clients fetched successfully", items, lq.Meta(total))
}

type clientStats struct {
	All           int64 `json:"all"`
	Active        int64 `json:"active"`
	Inactive      int64 `json:"inactive"`
	Deleted       int64 `json:"deleted"`
	NeverSignedIn int64 `json:"never_signed_in"`
}

// Stats GET /api/clients/stats?search=&company_id=&lot_id=
// Clients per status tab, for the same filters as Index. "all" leaves deleted out.
func (c *ClientController) Stats(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	p := db.ClientStatsParams{Search: lq.Text("search"), CompanyID: lq.Int4("company_id"), LotID: lq.Int4("lot_id")}
	if lq.Invalid(w) {
		return
	}
	s, err := c.q.ClientStats(r.Context(), p)
	if err != nil {
		serverError(w, "client stats", err)
		return
	}
	utils.Success(w, http.StatusOK, "client stats fetched successfully", clientStats{
		All: s.Total, Active: s.Active, Inactive: s.Inactive, Deleted: s.Deleted, NeverSignedIn: s.NeverSignedIn,
	})
}

// LotStats GET /api/clients/stats/lots?company_id=&lot_ids=6,7,8
// How many clients can see each lot of a company, lots with none included.
func (c *ClientController) LotStats(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	company, lots := lq.Int4("company_id"), lq.Int32List("lot_ids")
	if !company.Valid && lq.errs["company_id"] == "" {
		lq.errs["company_id"] = "company_id is required"
	}
	if lq.Invalid(w) {
		return
	}
	rows, err := c.q.ClientCountsByLot(r.Context(), db.ClientCountsByLotParams{CompanyID: company.Int32, LotIds: lots})
	if err != nil {
		serverError(w, "client lot stats", err)
		return
	}
	utils.Success(w, http.StatusOK, "client access by lot fetched successfully", rows)
}

// Store POST /api/clients
func (c *ClientController) Store(w http.ResponseWriter, r *http.Request) {
	var req requests.ClientRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(false) }) {
		return
	}
	hash, err := utils.HashPassword(*req.Password)
	if err != nil {
		serverError(w, "hash password", err)
		return
	}
	var client db.GetClientByIDRow
	err = c.inTx(r.Context(), func(q *db.Queries) error {
		if err := checkClient(r.Context(), q, 0, req.CompanyID.Int32(), &req); err != nil {
			return err
		}
		row, err := q.CreateClient(r.Context(), db.CreateClientParams{
			FirstName: *req.FirstName,
			LastName:  optText(req.LastName),
			Email:     *req.Email,
			Mobile:    optText(req.MobileString()),
			Password:  hash,
			CompanyID: req.CompanyID.Int32(),
		})
		if err != nil {
			return err
		}
		client = db.GetClientByIDRow(row)
		if req.IsActive != nil && !*req.IsActive {
			client.IsActive = false
			if err := q.SetClientActive(r.Context(), db.SetClientActiveParams{ID: client.ID, IsActive: false}); err != nil {
				return err
			}
		}
		if req.LotIDs != nil {
			return setClientLots(r.Context(), q, client.ID, *req.LotIDs)
		}
		return nil
	})
	if err != nil {
		writeClientSaveError(w, "create client", err)
		return
	}
	c.respond(w, r, http.StatusCreated, "client created successfully", client)
}

// Show GET /api/clients/{id}
func (c *ClientController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	row, err := c.q.GetClientByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "show client", err)
		return
	}
	c.respond(w, r, http.StatusOK, "client fetched successfully", row)
}

// Update PUT|PATCH /api/clients/{id} — omitted fields keep their value; a
// null last_name or mobile is emptied; the password changes only when not empty. Moving a client to another company without
// sending lot_ids removes their lots.
func (c *ClientController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.ClientRequest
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
	var client db.GetClientByIDRow
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		before, err := q.GetClientByID(r.Context(), id)
		if err != nil {
			return err
		}
		companyID := before.CompanyID
		if req.CompanyID != nil {
			companyID = req.CompanyID.Int32()
		}
		if err := checkClient(r.Context(), q, id, companyID, &req); err != nil {
			return err
		}
		row, err := q.UpdateClient(r.Context(), db.UpdateClientParams{
			ID:        id,
			FirstName: optText(req.FirstName),
			LastName:  optText(req.LastName),
			Email:     optText(req.Email),
			Mobile:    optText(req.MobileString()),
			CompanyID: optInt4(req.CompanyID),

			ClearLastName: req.ClearLastName,
			ClearMobile:   req.ClearMobile,
		})
		if err != nil {
			return err
		}
		client = db.GetClientByIDRow(row)
		if hash != "" {
			if err := q.UpdateClientPassword(r.Context(), db.UpdateClientPasswordParams{ID: id, Password: hash}); err != nil {
				return err
			}
		}
		if req.IsActive != nil && *req.IsActive != client.IsActive {
			client.IsActive = *req.IsActive
			if err := q.SetClientActive(r.Context(), db.SetClientActiveParams{ID: id, IsActive: *req.IsActive}); err != nil {
				return err
			}
		}
		switch {
		case req.LotIDs != nil:
			return setClientLots(r.Context(), q, id, *req.LotIDs)
		case before.CompanyID != client.CompanyID:
			return q.DeleteClientLots(r.Context(), id)
		}
		return nil
	})
	if err != nil {
		writeClientSaveError(w, "update client", err)
		return
	}
	c.respond(w, r, http.StatusOK, "client updated successfully", client)
}

// Destroy DELETE /api/clients/{id}
func (c *ClientController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := c.q.GetClientByID(r.Context(), id); err != nil {
		writeDBError(w, "delete client", err)
		return
	}
	if err := c.q.DeleteClient(r.Context(), id); err != nil {
		writeDeleteError(w, "delete client", err)
		return
	}
	utils.Success(w, http.StatusOK, "client deleted successfully", nil)
}

// Restore POST /api/clients/{id}/restore
func (c *ClientController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, "client", id, (*db.Queries).RestoreClient, liveCheck(c.q.GetClientByID)) {
		return
	}
	row, err := c.q.GetClientByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "restore client", err)
		return
	}
	c.respond(w, r, http.StatusOK, "client restored successfully", row)
}

// ForceDelete DELETE /api/clients/{id}/force
func (c *ClientController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, "client", id, (*db.Queries).ForceDeleteClient, liveCheck(c.q.GetClientByID))
	}
}
