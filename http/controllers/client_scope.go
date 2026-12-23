package controllers

// Client portal scope. Handlers that also serve /api/client/... routes call
// these; on staff routes there is no scope and nothing changes.
//
// A client sees only employees of their own company in their assigned lots:
//   - another company_id is a 403; a missing one means their own;
//   - a lot or employee outside the scope does not exist (404 for one record,
//     422 in a body, no rows in a list).

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/middleware"
	"backend_bgv/utils"
)

func clientScope(r *http.Request) *middleware.ClientScope {
	return middleware.ClientScopeFromContext(r.Context())
}

// scopeFilter applies the client's scope to a company and lot filter and returns
// the lot ids to filter by: nil (no filter) for staff, never nil for a client,
// so an empty result means no rows. Writes a 403 and returns false for another
// company's id.
func scopeFilter(w http.ResponseWriter, r *http.Request, company *pgtype.Int4, lot pgtype.Int4) ([]int32, bool) {
	s := clientScope(r)
	if s == nil {
		return nil, true
	}
	if company.Valid && company.Int32 != s.CompanyID {
		utils.Error(w, http.StatusForbidden, "you can only see your own company's data")
		return nil, false
	}
	*company = pgtype.Int4{Int32: s.CompanyID, Valid: true}
	if lot.Valid {
		if s.HasLot(lot.Int32) {
			return []int32{lot.Int32}, true
		}
		return []int32{}, true
	}
	return append([]int32{}, s.LotIDs...), true
}

// inClientScope reports whether a client may see the employee (always true for staff).
func inClientScope(r *http.Request, e db.Employee) bool {
	s := clientScope(r)
	if s == nil {
		return true
	}
	return e.CompanyID == s.CompanyID && e.LotID.Valid && s.HasLot(e.LotID.Int32)
}

// LoadClientScope is the middleware.ClientLoader: the client and their live
// lots in their own company.
func LoadClientScope(q *db.Queries) middleware.ClientLoader {
	return func(ctx context.Context, id int32) (*middleware.ClientScope, error) {
		c, err := q.GetClientByID(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, middleware.ErrClientNotFound
		}
		if err != nil {
			log.Printf("load client scope: %v", err)
			return nil, err
		}
		if !c.IsActive {
			return nil, middleware.ErrClientInactive
		}
		lots, err := q.ListClientLots(ctx, id)
		if err != nil {
			log.Printf("load client lots: %v", err)
			return nil, err
		}
		ids := make([]int32, 0, len(lots))
		for _, l := range lots {
			ids = append(ids, l.ID)
		}
		return &middleware.ClientScope{ClientID: c.ID, CompanyID: c.CompanyID, LotIDs: ids}, nil
	}
}
