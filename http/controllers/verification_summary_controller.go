package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/utils"
)

// Check statuses by rank (db view verification_check_ranks); 0 = no record yet.
var checkStatuses = []string{"not_started", "cleared", "closed", "initiated", "in_progress", "on_hold", "insufficient", "discrepancy"}

// checkRank is the rank for a status name, for the check_status filter.
func checkRank(status string) (int32, bool) {
	for i, s := range checkStatuses {
		if s == status {
			return int32(i), true
		}
	}
	return 0, false
}

// VerificationSummaryController reports each employee's status per check, and how
// many employees are at each overall status, for a company, a lot or everyone.
type VerificationSummaryController struct{ base }

func NewVerificationSummaryController(pool *pgxpool.Pool, q *db.Queries) *VerificationSummaryController {
	return &VerificationSummaryController{base: newBase(pool, q)}
}

type employeeChecks struct {
	EmployeeID int32 `json:"employee_id"`
	// Worst status over the employee's checks; not_started when there are none.
	Overall string `json:"overall"`
	// Worst status per check type that has at least one record.
	Checks map[string]string `json:"checks"`
}

type verificationSummary struct {
	// Employees in scope.
	Employees int64 `json:"employees"`
	// Employees per overall status (every status present, 0 when none).
	Overall map[string]int64 `json:"overall"`
	// Only for the employees named in employee_ids.
	Items []employeeChecks `json:"items"`
}

const maxSummaryIDs = 100

// Index GET /api/verification-summary?company_id=&lot_id=&employee_ids=1,2,3
func (c *VerificationSummaryController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	company, lot := lq.Int4("company_id"), lq.Int4("lot_id")
	var wanted []int32
	if raw := strings.TrimSpace(r.URL.Query().Get("employee_ids")); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			n, err := strconv.ParseInt(strings.TrimSpace(part), 10, 32)
			if err != nil || n <= 0 {
				lq.errs["employee_ids"] = "employee_ids must be a comma-separated list of positive integers"
				break
			}
			wanted = append(wanted, int32(n))
		}
		if len(wanted) > maxSummaryIDs {
			lq.errs["employee_ids"] = "employee_ids may name at most 100 employees"
		}
	}
	if lq.Invalid(w) {
		return
	}
	lotIDs, ok := scopeFilter(w, r, &company, lot)
	if !ok {
		return
	}
	if lotIDs != nil && len(wanted) > 0 {
		// A client gets items only for their own employees.
		visible, err := c.q.FilterEmployeeIDsInLots(r.Context(), db.FilterEmployeeIDsInLotsParams{Ids: wanted, LotIds: lotIDs})
		if err != nil {
			serverError(w, "verification summary", err)
			return
		}
		wanted = visible
	}

	total, err := c.q.CountEmployeesInScope(r.Context(), db.CountEmployeesInScopeParams{CompanyID: company, LotID: lot, LotIds: lotIDs})
	if err != nil {
		serverError(w, "verification summary", err)
		return
	}
	rows, err := c.q.EmployeeCheckRanks(r.Context(), db.EmployeeCheckRanksParams{CompanyID: company, LotID: lot, LotIds: lotIDs})
	if err != nil {
		serverError(w, "verification summary", err)
		return
	}

	worst := map[int32]int32{}
	checks := map[int32]map[string]string{}
	for _, row := range rows {
		if row.Rank > worst[row.EmployeeID] {
			worst[row.EmployeeID] = row.Rank
		}
		if checks[row.EmployeeID] == nil {
			checks[row.EmployeeID] = map[string]string{}
		}
		checks[row.EmployeeID][row.Kind] = checkStatuses[row.Rank]
	}

	out := verificationSummary{Employees: total, Overall: map[string]int64{}, Items: []employeeChecks{}}
	for _, s := range checkStatuses {
		out.Overall[s] = 0
	}
	for _, rank := range worst {
		out.Overall[checkStatuses[rank]]++
	}
	out.Overall["not_started"] = total - int64(len(worst))

	for _, id := range wanted {
		item := employeeChecks{EmployeeID: id, Overall: checkStatuses[worst[id]], Checks: checks[id]}
		if item.Checks == nil {
			item.Checks = map[string]string{}
		}
		out.Items = append(out.Items, item)
	}
	utils.Success(w, http.StatusOK, "verification summary fetched successfully", out)
}
