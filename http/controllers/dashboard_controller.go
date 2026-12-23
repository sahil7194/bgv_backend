package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

// verificationKinds: the eight check types, in display order.
var verificationKinds = []string{"identity", "education", "address", "icr", "pcc", "employment", "reference", "document"}

// Ranks from the verification_check_ranks view (see checkStatuses).
const (
	rankCleared      = 1
	rankInitiated    = 3
	rankInProgress   = 4
	rankOnHold       = 5
	rankInsufficient = 6
	rankDiscrepancy  = 7
)

// DashboardController serves the dashboard summary, recent verifications across
// all check types, an employee's check progress, and the header search.
type DashboardController struct{ base }

func NewDashboardController(pool *pgxpool.Pool, q *db.Queries) *DashboardController {
	return &DashboardController{base: newBase(pool, q)}
}

// intParam reads an optional integer query param in [1, max], defaulting to def.
func (q *listQuery) intParam(key string, def, max int32) int32 {
	v := q.values.Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil || n < 1 || n > int64(max) {
		q.errs[key] = key + " must be between 1 and " + strconv.Itoa(int(max))
		return def
	}
	return int32(n)
}

type checkCount struct {
	Type    string `json:"type"`
	Cleared int64  `json:"cleared"`
	Total   int64  `json:"total"`
}

type dashboardSummary struct {
	Employees     int64        `json:"employees"`
	Companies     int64        `json:"companies"`
	Initiated     int64        `json:"initiated"`
	InProgress    int64        `json:"in_progress"`
	Insufficient  int64        `json:"insufficient"`
	Cleared       int64        `json:"cleared"`
	Discrepancies int64        `json:"discrepancies"`
	ByType        []checkCount `json:"by_type"`
}

// Summary GET /api/dashboard?company_id=&lot_id= (also served at /api/dashboard/summary)
func (c *DashboardController) Summary(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	company, lot := lq.Int4("company_id"), lq.Int4("lot_id")
	if lq.Invalid(w) {
		return
	}
	lotIDs, ok := scopeFilter(w, r, &company, lot)
	if !ok {
		return
	}
	ctx := r.Context()

	employees, err := c.q.CountEmployeesInScope(ctx, db.CountEmployeesInScopeParams{CompanyID: company, LotID: lot, LotIds: lotIDs})
	if err != nil {
		serverError(w, "dashboard summary", err)
		return
	}
	companies, err := c.q.CountCompaniesInScope(ctx, db.CountCompaniesInScopeParams{CompanyID: company, LotID: lot})
	if err != nil {
		serverError(w, "dashboard summary", err)
		return
	}
	rows, err := c.q.DashboardCheckCounts(ctx, db.DashboardCheckCountsParams{CompanyID: company, LotID: lot, LotIds: lotIDs})
	if err != nil {
		serverError(w, "dashboard summary", err)
		return
	}

	out := dashboardSummary{Employees: employees, Companies: companies, ByType: make([]checkCount, len(verificationKinds))}
	byKind := map[string]*checkCount{}
	for i, k := range verificationKinds {
		out.ByType[i] = checkCount{Type: k}
		byKind[k] = &out.ByType[i]
	}
	for _, row := range rows {
		switch row.Rank {
		case rankCleared:
			out.Cleared += row.Total
		case rankInitiated:
			out.Initiated += row.Total
		case rankInProgress, rankOnHold:
			out.InProgress += row.Total
		case rankInsufficient:
			out.Insufficient += row.Total
		case rankDiscrepancy:
			out.Discrepancies += row.Total
		}
		if t := byKind[row.Kind]; t != nil {
			t.Total += row.Total
			if row.Rank == rankCleared {
				t.Cleared += row.Total
			}
		}
	}
	utils.Success(w, http.StatusOK, "Dashboard summary", out)
}

type recentEmployee struct {
	ID        int32             `json:"id"`
	FirstName string            `json:"first_name"`
	LastName  *string           `json:"last_name"`
	Email     string            `json:"email"`
	Mobile    *string           `json:"mobile"`
	Company   resources.IDName  `json:"company"`
	Lot       *resources.IDName `json:"lot"`
}

type recentVerification struct {
	ID                 int32            `json:"id"`
	Type               string           `json:"type"`
	Employee           recentEmployee   `json:"employee"`
	VerificationStatus resources.IDName `json:"verification_status"`
	ClientReview       *string          `json:"client_review"`
	InitiatedAt        *string          `json:"initiated_at"`
}

// Recent GET /api/verifications/recent?limit=6&company_id=&lot_id=
func (c *DashboardController) Recent(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	company, lot := lq.Int4("company_id"), lq.Int4("lot_id")
	limit := lq.intParam("limit", 6, 50)
	if lq.Invalid(w) {
		return
	}
	lotIDs, ok := scopeFilter(w, r, &company, lot)
	if !ok {
		return
	}

	rows, err := c.q.RecentVerifications(r.Context(), db.RecentVerificationsParams{CompanyID: company, LotID: lot, LotIds: lotIDs, Limit: limit})
	if err != nil {
		serverError(w, "recent verifications", err)
		return
	}
	out := mapSlice(rows, func(v db.RecentVerificationsRow) recentVerification {
		emp := recentEmployee{
			ID:        v.EmployeeID,
			FirstName: v.FirstName,
			LastName:  resources.Text(v.LastName),
			Email:     v.Email,
			Mobile:    resources.Text(v.Mobile),
			Company:   resources.IDName{ID: v.CompanyID, Name: v.CompanyName},
		}
		if v.LotID.Valid {
			emp.Lot = &resources.IDName{ID: v.LotID.Int32, Name: v.LotName.String}
		}
		return recentVerification{
			ID:                 v.ID,
			Type:               v.Kind,
			Employee:           emp,
			VerificationStatus: resources.IDName{ID: v.StatusID, Name: v.StatusTitle},
			ClientReview:       resources.Text(v.ClientReview),
			InitiatedAt:        resources.NullableTimestamp(v.InitiatedAt),
		}
	})
	utils.Success(w, http.StatusOK, "Recent verifications", out)
}

type checkProgress struct {
	Cleared int64 `json:"cleared"`
	Total   int64 `json:"total"`
}

// EmployeeProgress GET /api/employees/{id}/verification-progress
// Cleared (rank 1) and total live records per check type; every type is present.
func (c *DashboardController) EmployeeProgress(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	if _, err := c.q.GetEmployeeByID(ctx, id); err != nil {
		writeDBError(w, "employee verification progress", err)
		return
	}
	rows, err := c.q.EmployeeCheckProgress(ctx, id)
	if err != nil {
		serverError(w, "employee verification progress", err)
		return
	}
	out := make(map[string]checkProgress, len(verificationKinds))
	for _, k := range verificationKinds {
		out[k] = checkProgress{}
	}
	for _, row := range rows {
		out[row.Kind] = checkProgress{Cleared: row.Cleared, Total: row.Total}
	}
	utils.Success(w, http.StatusOK, "verification progress fetched successfully", out)
}

type searchEmployee struct {
	ID      int32            `json:"id"`
	Name    string           `json:"name"`
	Email   string           `json:"email"`
	Company resources.IDName `json:"company"`
}

type searchLot struct {
	ID      int32            `json:"id"`
	Name    string           `json:"name"`
	Company resources.IDName `json:"company"`
}

type searchResults struct {
	Employees []searchEmployee   `json:"employees"`
	Companies []resources.IDName `json:"companies"`
	Lots      []searchLot        `json:"lots"`
}

// likeEscaper makes user input literal inside an ILIKE pattern.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Search GET /api/search?q=asha&limit=5
// Matches employees (name, email, mobile), companies and lots; up to limit of each.
func (c *DashboardController) Search(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	term := strings.TrimSpace(lq.values.Get("q"))
	if utf8.RuneCountInString(term) < 2 {
		lq.errs["q"] = "q must be at least 2 characters"
	} else if utf8.RuneCountInString(term) > 100 {
		lq.errs["q"] = "q may not be longer than 100 characters"
	}
	limit := lq.intParam("limit", 5, 20)
	if lq.Invalid(w) {
		return
	}
	pattern := "%" + likeEscaper.Replace(term) + "%"
	ctx := r.Context()

	emps, err := c.q.SearchEmployees(ctx, db.SearchEmployeesParams{Pattern: pattern, Limit: limit})
	if err != nil {
		serverError(w, "search", err)
		return
	}
	comps, err := c.q.SearchCompanies(ctx, db.SearchCompaniesParams{Pattern: pattern, Limit: limit})
	if err != nil {
		serverError(w, "search", err)
		return
	}
	lots, err := c.q.SearchLots(ctx, db.SearchLotsParams{Pattern: pattern, Limit: limit})
	if err != nil {
		serverError(w, "search", err)
		return
	}

	out := searchResults{
		Employees: mapSlice(emps, func(e db.SearchEmployeesRow) searchEmployee {
			name := e.FirstName
			if e.LastName.Valid && e.LastName.String != "" {
				name += " " + e.LastName.String
			}
			return searchEmployee{ID: e.ID, Name: name, Email: e.Email, Company: resources.IDName{ID: e.CompanyID, Name: e.CompanyName}}
		}),
		Companies: mapSlice(comps, func(c db.SearchCompaniesRow) resources.IDName {
			return resources.IDName{ID: c.ID, Name: c.Name}
		}),
		Lots: mapSlice(lots, func(l db.SearchLotsRow) searchLot {
			return searchLot{ID: l.ID, Name: l.Name, Company: resources.IDName{ID: l.CompanyID, Name: l.CompanyName}}
		}),
	}
	utils.Success(w, http.StatusOK, "search results fetched successfully", out)
}
