package controllers

import (
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

// StatsController serves the counts pages show above and beside their lists, so a
// page needs one call instead of one per lot or per status.
type StatsController struct{ base }

func NewStatsController(pool *pgxpool.Pool, q *db.Queries) *StatsController {
	return &StatsController{base: newBase(pool, q)}
}

// overallCounts is employees per worst check status, every status present (0 when
// none), keyed like GET /api/verification-summary's "overall". The values add up to
// the employee count.
type overallCounts map[string]int64

func newOverallCounts() overallCounts {
	o := make(overallCounts, len(checkStatuses))
	for _, s := range checkStatuses {
		o[s] = 0
	}
	return o
}

func (o overallCounts) add(rank int32, n int64) {
	if rank >= 0 && int(rank) < len(checkStatuses) {
		o[checkStatuses[rank]] += n
	}
}

type companyStats struct {
	CompanyID int32         `json:"company_id"`
	Lots      int64         `json:"lots"`
	Employees int64         `json:"employees"`
	Contacts  int64         `json:"contacts"`
	Overall   overallCounts `json:"overall"`
}

// Company GET /api/companies/{id}/stats
func (c *StatsController) Company(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	if _, err := c.q.GetCompanyByID(ctx, id); err != nil {
		writeDBError(w, "company stats", err)
		return
	}
	company := pgtype.Int4{Int32: id, Valid: true}
	lots, err := c.q.CountLots(ctx, db.CountLotsParams{CompanyID: company})
	if err != nil {
		serverError(w, "company stats", err)
		return
	}
	contacts, err := c.q.CountContacts(ctx, db.CountContactsParams{CompanyID: company})
	if err != nil {
		serverError(w, "company stats", err)
		return
	}
	rows, err := c.q.EmployeeRankCountsByLot(ctx, db.EmployeeRankCountsByLotParams{CompanyID: company})
	if err != nil {
		serverError(w, "company stats", err)
		return
	}
	out := companyStats{CompanyID: id, Lots: lots, Contacts: contacts, Overall: newOverallCounts()}
	for _, row := range rows {
		out.Employees += row.Employees
		out.Overall.add(row.Rank, row.Employees)
	}
	utils.Success(w, http.StatusOK, "company stats fetched successfully", out)
}

type lotStats struct {
	ID        int32         `json:"id"`
	Name      string        `json:"name"`
	IsActive  bool          `json:"is_active"`
	CreatedAt string        `json:"created_at"`
	Employees int64         `json:"employees"`
	Overall   overallCounts `json:"overall"`
}

// Lots GET /api/lots/stats?company_id=&search=&is_active=&page=&per_page=
// The same page of lots as GET /api/lots, each with its employees' status counts.
func (c *StatsController) Lots(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	search, company, active := lq.Text("search"), lq.Int4("company_id"), lq.Bool("is_active")
	if lq.Invalid(w) {
		return
	}
	scoped, ok := scopeFilter(w, r, &company, pgtype.Int4{})
	if !ok {
		return
	}
	ctx := r.Context()
	lots, err := c.q.ListLots(ctx, db.ListLotsParams{Search: search, CompanyID: company, LotIds: scoped, IsActive: active, Limit: lq.Limit(), Offset: lq.Offset()})
	if err != nil {
		serverError(w, "lot stats", err)
		return
	}
	total, err := c.q.CountLots(ctx, db.CountLotsParams{Search: search, CompanyID: company, LotIds: scoped, IsActive: active})
	if err != nil {
		serverError(w, "lot stats", err)
		return
	}

	items := make([]lotStats, len(lots))
	ids := make([]int32, len(lots))
	for i, l := range lots {
		ids[i] = l.ID
		items[i] = lotStats{ID: l.ID, Name: l.Name, IsActive: l.IsActive, CreatedAt: resources.Timestamp(l.CreatedAt), Overall: newOverallCounts()}
	}
	if len(ids) > 0 {
		// One query for the whole page, grouped by lot.
		rows, err := c.q.EmployeeRankCountsByLot(ctx, db.EmployeeRankCountsByLotParams{LotIds: ids})
		if err != nil {
			serverError(w, "lot stats", err)
			return
		}
		for _, row := range rows {
			i := slices.Index(ids, row.LotID.Int32)
			if !row.LotID.Valid || i < 0 {
				continue
			}
			items[i].Employees += row.Employees
			items[i].Overall.add(row.Rank, row.Employees)
		}
	}
	utils.Paginated(w, "lot stats fetched successfully", items, lq.Meta(total))
}

type statusCount struct {
	ID    int32   `json:"id"`
	Name  string  `json:"name"`
	Type  *string `json:"type"`
	Count int64   `json:"count"`
}

type statusCounts struct {
	Type     string        `json:"type"`
	Total    int64         `json:"total"`
	Statuses []statusCount `json:"statuses"`
}

// VerificationStatuses GET /api/verifications/{type}/status-counts?employee_id=&company_id=&lot_id=
// Records of one check type per active status, plus the total over every status.
func (c *StatsController) VerificationStatuses(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("type")
	if !slices.Contains(verificationKinds, kind) {
		utils.Error(w, http.StatusNotFound, "unknown verification type")
		return
	}
	lq := newListQuery(r)
	employee, company, lot := lq.Int4("employee_id"), lq.Int4("company_id"), lq.Int4("lot_id")
	if lq.Invalid(w) {
		return
	}
	ctx := r.Context()
	rows, err := c.q.VerificationRecordCountsByStatus(ctx, db.VerificationRecordCountsByStatusParams{Kind: kind, EmployeeID: employee, CompanyID: company, LotID: lot})
	if err != nil {
		serverError(w, "verification status counts", err)
		return
	}
	statuses, err := c.q.ListActiveVerificationStatuses(ctx)
	if err != nil {
		serverError(w, "verification status counts", err)
		return
	}

	byStatus := make(map[int32]int64, len(rows))
	out := statusCounts{Type: kind, Statuses: make([]statusCount, len(statuses))}
	for _, row := range rows {
		byStatus[row.VerificationStatusID] = row.Records
		out.Total += row.Records
	}
	for i, s := range statuses {
		var t *string
		if s.Type.Valid {
			t = &s.Type.String
		}
		out.Statuses[i] = statusCount{ID: s.ID, Name: s.Title, Type: t, Count: byStatus[s.ID]}
	}
	utils.Success(w, http.StatusOK, "verification status counts fetched successfully", out)
}
