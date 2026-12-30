package controllers

// Who can see one lot in the client portal: /api/lots/{id}/clients.

import (
	"context"
	"fmt"
	"net/http"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/requests"
	"backend_bgv/utils"
)

type lotClient struct {
	ID       int32  `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type lotClients struct {
	LotID   int32       `json:"lot_id"`
	Clients []lotClient `json:"clients"`
}

func loadLotClients(ctx context.Context, q *db.Queries, lotID int32) (lotClients, error) {
	rows, err := q.ListLotClients(ctx, lotID)
	return lotClients{LotID: lotID, Clients: mapSlice(rows, func(c db.ListLotClientsRow) lotClient {
		name := c.FirstName
		if c.LastName.String != "" {
			name += " " + c.LastName.String
		}
		return lotClient{ID: c.ID, Name: name, IsActive: c.IsActive}
	})}, err
}

// LotClients GET /api/lots/{id}/clients
func (c *ClientController) LotClients(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := c.q.GetLotByID(r.Context(), id); err != nil {
		writeDBError(w, "lot clients", err)
		return
	}
	out, err := loadLotClients(r.Context(), c.q, id)
	if err != nil {
		serverError(w, "lot clients", err)
		return
	}
	utils.Success(w, http.StatusOK, "lot clients fetched successfully", out)
}

// SetLotClients PUT /api/lots/{id}/clients replaces who can see the lot, all or
// nothing. The clients' other lots don't change.
func (c *ClientController) SetLotClients(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.LotClientsRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate() }) {
		return
	}
	ctx, want := r.Context(), idsToInt32(*req.ClientIDs)
	var out lotClients
	err := c.inTx(ctx, func(q *db.Queries) error {
		lot, err := q.LockLot(ctx, id)
		if err != nil {
			return err
		}
		clients, err := q.LockClientsByIDs(ctx, want)
		if err != nil {
			return err
		}
		clientCompany := make(map[int32]int32, len(clients))
		for _, cl := range clients {
			clientCompany[cl.ID] = cl.CompanyID
		}
		errs := fieldErrors{}
		for i, clientID := range want {
			if company, ok := clientCompany[clientID]; !ok {
				errs[fmt.Sprintf("client_ids.%d", i)] = "client does not exist"
			} else if company != lot.CompanyID {
				errs[fmt.Sprintf("client_ids.%d", i)] = "client does not belong to this lot's company"
			}
		}
		if len(errs) > 0 {
			return errs
		}
		if err := q.RemoveOtherLotClients(ctx, db.RemoveOtherLotClientsParams{LotID: id, ClientIds: want}); err != nil {
			return err
		}
		if err := q.AddLotClients(ctx, db.AddLotClientsParams{LotID: id, ClientIds: want}); err != nil {
			return err
		}
		out, err = loadLotClients(ctx, q, id)
		return err
	})
	if err != nil {
		writeDBError(w, "set lot clients", err)
		return
	}
	utils.Success(w, http.StatusOK, "lot access saved successfully", out)
}
