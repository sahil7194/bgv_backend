package controllers

// Client portal endpoints that differ from the staff ones in what they return:
// lots without prices, and verification records with only client-safe fields.

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

type ClientPortalController struct{ base }

func NewClientPortalController(pool *pgxpool.Pool, q *db.Queries) *ClientPortalController {
	return &ClientPortalController{base: newBase(pool, q)}
}

type clientLot struct {
	ID        int32            `json:"id"`
	Name      string           `json:"name"`
	IsActive  bool             `json:"is_active"`
	Company   resources.IDName `json:"company"`
	Settings  clientSettings   `json:"settings"`
	CreatedAt string           `json:"created_at"`
}

type clientSettings struct {
	Verifications map[string]clientCheckSetting `json:"verifications"`
}

type clientCheckSetting struct {
	Count int `json:"count"`
}

// lotCountsOnly keeps only each check's count from a lot's settings: clients
// never see prices or the rest of the configuration.
func lotCountsOnly(raw []byte) clientSettings {
	out := clientSettings{Verifications: map[string]clientCheckSetting{}}
	var s struct {
		Verifications map[string]struct {
			Count *float64 `json:"count"`
		} `json:"verifications"`
	}
	if json.Unmarshal(raw, &s) != nil {
		return out
	}
	for name, v := range s.Verifications {
		n := 0
		if v.Count != nil && *v.Count > 0 {
			n = int(*v.Count)
		}
		out.Verifications[name] = clientCheckSetting{Count: n}
	}
	return out
}

// Lots GET /api/client/lots?company_id=&search=&is_active=&page=&per_page= — the client's lots.
func (c *ClientPortalController) Lots(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	search, company, active := lq.Text("search"), lq.Int4("company_id"), lq.Bool("is_active")
	if lq.Invalid(w) {
		return
	}
	scoped, ok := scopeFilter(w, r, &company, lq.Int4("lot_id"))
	if !ok {
		return
	}
	ctx := r.Context()
	rows, err := c.q.ListLots(ctx, db.ListLotsParams{Search: search, CompanyID: company, LotIds: scoped, IsActive: active, Limit: lq.Limit(), Offset: lq.Offset()})
	if err != nil {
		serverError(w, "client lots", err)
		return
	}
	total, err := c.q.CountLots(ctx, db.CountLotsParams{Search: search, CompanyID: company, LotIds: scoped, IsActive: active})
	if err != nil {
		serverError(w, "client lots", err)
		return
	}
	companies := refCache{}
	items := make([]clientLot, 0, len(rows))
	for _, l := range rows {
		co, err := companies.get(ctx, l.CompanyID, companyName(c.q))
		if err != nil {
			serverError(w, "client lots", err)
			return
		}
		item := clientLot{ID: l.ID, Name: l.Name, IsActive: l.IsActive, Settings: lotCountsOnly(l.Settings), CreatedAt: resources.Timestamp(l.CreatedAt)}
		if co != nil {
			item.Company = *co
		}
		items = append(items, item)
	}
	utils.Paginated(w, "lots fetched successfully", items, lq.Meta(total))
}

// clientVerificationFields are the type-specific fields a client may see, by
// table. Relations (state, district, country, company) come as {id, name}.
// Never: internal notes, QA, vendor, fees and payments, portal logins, salary,
// HR or referee contacts, referee feedback, files.
var clientVerificationFields = map[string][]string{
	"identity_verifications":   {"document_type", "doc_number", "name", "dob", "completed_at"},
	"education_verifications":  {"college_name", "institute", "course_name", "course_level", "education_discipline", "passing_year", "enrollment_number", "country", "completed_at"},
	"address_verifications":    {"current_address", "landmark", "district", "state", "pincode", "residing_from", "residing_to", "verification_date"},
	"icr_verifications":        {"icr_type", "address", "landmark", "district", "state", "pincode", "completed_at"},
	"pcc_verifications":        {"address", "landmark", "district", "state", "pincode", "police_station", "pcc_application_number", "application_date", "report_date"},
	"employment_verifications": {"company_name", "company", "designation", "department", "employee_code", "employment_type", "joining_date", "last_date", "verification_date"},
	"reference_verifications":  {"reference_name", "reference_company_name", "association_with_reference", "known_since", "verification_date"},
	"document_verifications":   {"document_type", "doc_number", "name", "issuing_authority", "issue_date", "expiry_date", "completed_at"},
}

// Shown for every type that has them (identity and PCC have no insufficiency dates).
var clientInsufficiencyFields = []string{"insufficiency_raised_on", "insufficiency_cleared_on"}

// maskDocNumber keeps the last four characters.
func maskDocNumber(v any) any {
	s, ok := v.(string)
	if !ok {
		return v
	}
	r := []rune(s)
	if len(r) <= 4 {
		return s
	}
	return string(r[len(r)-4:])
}

// ClientIndex GET /api/client/{type}-verifications?employee_id=&page=&per_page=
// One employee's records, client-safe fields only. employee_id is required; an
// employee outside the client's lots has no records.
func (c *VerificationController) ClientIndex(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	employee := lq.Int4("employee_id")
	if !employee.Valid {
		if _, bad := lq.errs["employee_id"]; !bad {
			lq.errs["employee_id"] = "employee_id is required"
		}
	}
	if lq.Invalid(w) {
		return
	}
	ctx := r.Context()
	empty := func() { utils.Paginated(w, c.plural+" fetched successfully", []map[string]any{}, lq.Meta(0)) }
	e, err := c.q.GetEmployeeByID(ctx, employee.Int32)
	if err != nil || !inClientScope(r, e) {
		empty()
		return
	}
	rows, err := c.store.list(ctx, c.q, db.ListIdentityVerificationsParams{EmployeeID: employee, Limit: lq.Limit(), Offset: lq.Offset()})
	if err != nil {
		serverError(w, "client "+c.plural, err)
		return
	}
	total, err := c.store.count(ctx, c.q, db.CountIdentityVerificationsParams{EmployeeID: employee})
	if err != nil {
		serverError(w, "client "+c.plural, err)
		return
	}
	ids := make([]int32, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	fields, err := readFields(ctx, c.pool, c.table, ids, false, dataCipher)
	if err != nil {
		serverError(w, "client "+c.plural, err)
		return
	}
	refs := newVerificationRefs()
	allowed := append(append([]string{}, clientVerificationFields[c.table]...), clientInsufficiencyFields...)
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		status, err := refs.statuses.get(ctx, row.VerificationStatusID, verificationStatusName(c.q))
		if err != nil {
			serverError(w, "client "+c.plural, err)
			return
		}
		item := map[string]any{
			"id":                  row.ID,
			"verification_status": status,
			"client_review":       resources.Text(row.ClientReview),
			"initiated_at":        resources.NullableTimestamp(row.InitiatedAt),
		}
		f := fields[row.ID]
		for _, key := range allowed {
			if v, ok := f[key]; ok {
				if key == "doc_number" {
					v = maskDocNumber(v)
				}
				item[key] = v
			}
		}
		items = append(items, item)
	}
	utils.Paginated(w, c.plural+" fetched successfully", items, lq.Meta(total))
}
