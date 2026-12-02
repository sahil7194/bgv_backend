package routes

import (
	"net/http"
	"testing"
)

// resourceCase is a request that must be rejected before touching the database.
type resourceCase struct {
	name, method, path, body string
	status                   int
	errField                 string
}

func bearer(t *testing.T) string {
	t.Helper()
	_, jwt := newTestServer()
	tok, err := jwt.Generate(1, "test@user.com")
	if err != nil {
		t.Fatal(err)
	}
	return "Bearer " + tok
}

func runResourceCases(t *testing.T, cases []resourceCase) {
	t.Helper()
	h, _ := newTestServer()
	authz := bearer(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec, resp := do(h, tc.method, tc.path, tc.body, authz)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tc.status, rec.Body.String())
			}
			if resp.Success {
				t.Fatal("expected success=false")
			}
			if tc.errField != "" && resp.Errors[tc.errField] == "" {
				t.Fatalf("expected error on %q, got %v", tc.errField, resp.Errors)
			}
		})
	}
}

// requireAuth checks every CRUD route under prefix rejects anonymous requests.
func requireAuth(t *testing.T, prefix string) {
	t.Helper()
	h, _ := newTestServer()
	for _, rt := range []struct{ method, path string }{
		{http.MethodGet, prefix},
		{http.MethodPost, prefix},
		{http.MethodGet, prefix + "/1"},
		{http.MethodPut, prefix + "/1"},
		{http.MethodPatch, prefix + "/1"},
		{http.MethodDelete, prefix + "/1"},
	} {
		if rec, _ := do(h, rt.method, rt.path, "{}", ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s status = %d, want 401", rt.method, rt.path, rec.Code)
		}
	}
}

// commonCases are path/query/body checks shared by every resource.
func commonCases(prefix string) []resourceCase {
	return []resourceCase{
		{"bad id", http.MethodGet, prefix + "/abc", "", 400, ""},
		{"zero id", http.MethodDelete, prefix + "/0", "", 400, ""},
		{"bad page", http.MethodGet, prefix + "?page=0", "", 422, "page"},
		{"per_page too large", http.MethodGet, prefix + "?per_page=500", "", 422, "per_page"},
		{"bad is_active filter", http.MethodGet, prefix + "?is_active=maybe", "", 422, "is_active"},
		{"create empty body", http.MethodPost, prefix, "", 400, ""},
		{"create invalid json", http.MethodPost, prefix, "{", 400, ""},
	}
}

func TestTeamRoutes(t *testing.T) {
	requireAuth(t, "/api/teams")
	runResourceCases(t, append(commonCases("/api/teams"),
		resourceCase{"create missing name", http.MethodPost, "/api/teams", `{"is_active":true}`, 422, "name"},
		resourceCase{"create blank name", http.MethodPost, "/api/teams", `{"name":"   "}`, 422, "name"},
		resourceCase{"create long name", http.MethodPost, "/api/teams", `{"name":"` + longString(151) + `"}`, 422, "name"},
		resourceCase{"create bad is_active", http.MethodPost, "/api/teams", `{"name":"a","is_active":"yes"}`, 400, ""},
		resourceCase{"update long name", http.MethodPut, "/api/teams/1", `{"name":"` + longString(151) + `"}`, 422, "name"},
	))
}

func TestLevelRoutes(t *testing.T) {
	requireAuth(t, "/api/levels")
	runResourceCases(t, append(commonCases("/api/levels"),
		resourceCase{"create missing team", http.MethodPost, "/api/levels", `{"name":"L1"}`, 422, "team_id"},
		resourceCase{"create missing name", http.MethodPost, "/api/levels", `{"team_id":1}`, 422, "name"},
		resourceCase{"create bad team id", http.MethodPost, "/api/levels", `{"name":"L1","team_id":0}`, 422, "team_id"},
		resourceCase{"create non-numeric team", http.MethodPost, "/api/levels", `{"name":"L1","team_id":"x"}`, 400, ""},
		resourceCase{"bad team filter", http.MethodGet, "/api/levels?team_id=x", "", 422, "team_id"},
	))
}

func TestUserRoutes(t *testing.T) {
	const valid = `"first_name":"test","email":"test@user.com","password":"test@1234"`
	requireAuth(t, "/api/users")
	runResourceCases(t, append(commonCases("/api/users"),
		resourceCase{"create missing first_name", http.MethodPost, "/api/users", `{"email":"a@b.com","password":"test@1234"}`, 422, "first_name"},
		resourceCase{"create missing email", http.MethodPost, "/api/users", `{"first_name":"a","password":"test@1234"}`, 422, "email"},
		resourceCase{"create missing password", http.MethodPost, "/api/users", `{"first_name":"a","email":"a@b.com"}`, 422, "password"},
		resourceCase{"create short password", http.MethodPost, "/api/users", `{"first_name":"a","email":"a@b.com","password":"x"}`, 422, "password"},
		resourceCase{"create bad gender", http.MethodPost, "/api/users", `{` + valid + `,"gender":"x"}`, 422, "gender"},
		resourceCase{"create bad dob format", http.MethodPost, "/api/users", `{` + valid + `,"date_of_birth":"1999-08-30"}`, 422, "date_of_birth"},
		resourceCase{"create future dob", http.MethodPost, "/api/users", `{` + valid + `,"date_of_birth":"30-08-2999"}`, 422, "date_of_birth"},
		resourceCase{"create bad mobile", http.MethodPost, "/api/users", `{` + valid + `,"mobile":12345}`, 422, "mobile"},
		resourceCase{"create bad team", http.MethodPost, "/api/users", `{` + valid + `,"team_id":-1}`, 422, "team_id"},
		resourceCase{"update bad email", http.MethodPut, "/api/users/2", `{"email":"nope"}`, 422, "email"},
		resourceCase{"delete self", http.MethodDelete, "/api/users/1", "", 422, ""},
		resourceCase{"deactivate self", http.MethodPatch, "/api/users/1", `{"is_active":false}`, 422, "is_active"},
		resourceCase{"bad level filter", http.MethodGet, "/api/users?level_id=abc", "", 422, "level_id"},
	))
}

// masterCases covers name-only master tables.
func masterCases(prefix string, maxLen int) []resourceCase {
	return append(commonCases(prefix),
		resourceCase{"create missing name", http.MethodPost, prefix, `{"is_active":true}`, 422, "name"},
		resourceCase{"create long name", http.MethodPost, prefix, `{"name":"` + longString(maxLen+1) + `"}`, 422, "name"},
		resourceCase{"update long name", http.MethodPut, prefix + "/1", `{"name":"` + longString(maxLen+1) + `"}`, 422, "name"},
	)
}

func TestCountryRoutes(t *testing.T) {
	requireAuth(t, "/api/countries")
	runResourceCases(t, masterCases("/api/countries", 150))
}

// childCases covers parent-scoped master tables.
func childCases(prefix, parentKey string, maxLen int) []resourceCase {
	return append(commonCases(prefix),
		resourceCase{"create missing parent", http.MethodPost, prefix, `{"name":"x"}`, 422, parentKey},
		resourceCase{"create missing name", http.MethodPost, prefix, `{"` + parentKey + `":1}`, 422, "name"},
		resourceCase{"create bad parent", http.MethodPost, prefix, `{"name":"x","` + parentKey + `":0}`, 422, parentKey},
		resourceCase{"create long name", http.MethodPost, prefix, `{"name":"` + longString(maxLen+1) + `","` + parentKey + `":1}`, 422, "name"},
		resourceCase{"bad parent filter", http.MethodGet, prefix + "?" + parentKey + "=x", "", 422, parentKey},
	)
}

func TestStateRoutes(t *testing.T) {
	requireAuth(t, "/api/states")
	runResourceCases(t, childCases("/api/states", "country_id", 150))
}

func TestDistrictRoutes(t *testing.T) {
	requireAuth(t, "/api/districts")
	runResourceCases(t, childCases("/api/districts", "state_id", 150))
}

func TestTalukaRoutes(t *testing.T) {
	requireAuth(t, "/api/talukas")
	runResourceCases(t, childCases("/api/talukas", "district_id", 150))
}

func TestAddressTypeRoutes(t *testing.T) {
	requireAuth(t, "/api/address-types")
	runResourceCases(t, masterCases("/api/address-types", 100))
}

func TestContactTypeRoutes(t *testing.T) {
	requireAuth(t, "/api/contact-types")
	runResourceCases(t, masterCases("/api/contact-types", 100))
}

func TestVerificationStatusRoutes(t *testing.T) {
	const p = "/api/verification-statuses"
	requireAuth(t, p)
	runResourceCases(t, append(commonCases(p),
		resourceCase{"create missing title", http.MethodPost, p, `{"type":"x"}`, 422, "title"},
		resourceCase{"create long type", http.MethodPost, p, `{"title":"x","type":"` + longString(101) + `"}`, 422, "type"},
		resourceCase{"update long show_on_report", http.MethodPut, p + "/1", `{"show_on_report":"` + longString(256) + `"}`, 422, "show_on_report"},
	))
}

func TestAddressRoutes(t *testing.T) {
	const p = "/api/addresses"
	requireAuth(t, p)
	runResourceCases(t, append(commonCases(p),
		resourceCase{"create missing type", http.MethodPost, p, `{"line_one":"a"}`, 422, "address_type_id"},
		resourceCase{"create missing line_one", http.MethodPost, p, `{"address_type_id":"1"}`, 422, "line_one"},
		resourceCase{"create bad pin", http.MethodPost, p, `{"address_type_id":1,"line_one":"a","pin_code":"12ab"}`, 422, "pin_code"},
		resourceCase{"create bad state", http.MethodPost, p, `{"address_type_id":1,"line_one":"a","state_id":-2}`, 422, "state_id"},
		resourceCase{"bad taluka filter", http.MethodGet, p + "?taluka_id=x", "", 422, "taluka_id"},
	))
}

func TestCompanyRoutes(t *testing.T) {
	const p = "/api/companies"
	requireAuth(t, p)
	runResourceCases(t, append(commonCases(p),
		resourceCase{"create missing name", http.MethodPost, p, `{"website":"www.test.com"}`, 422, "name"},
		resourceCase{"create long official name alias", http.MethodPost, p, `{"name":"a","offical_name":"` + longString(256) + `"}`, 422, "official_name"},
		resourceCase{"create incomplete registered address", http.MethodPost, p, `{"name":"a","registered_address":{"line_one":"x"}}`, 422, "registered_address.address_type_id"},
		resourceCase{"create bad corporate pin", http.MethodPost, p, `{"name":"a","corporate_address":{"address_type_id":"1","line_one":"x","pin_code":"ab"}}`, 422, "corporate_address.pin_code"},
		resourceCase{"update bad nested id", http.MethodPut, p + "/1", `{"registered_address":{"state_id":0}}`, 422, "registered_address.state_id"},
	))
}

func TestLotRoutes(t *testing.T) {
	requireAuth(t, "/api/lots")
	runResourceCases(t, childCases("/api/lots", "company_id", 150))
}

func TestContactRoutes(t *testing.T) {
	const p = "/api/contacts"
	requireAuth(t, p)
	runResourceCases(t, append(commonCases(p),
		resourceCase{"create missing name", http.MethodPost, p, `{"company_id":1,"contact_type_id":1}`, 422, "name"},
		resourceCase{"create missing company", http.MethodPost, p, `{"name":"a","contact_type_id":1}`, 422, "company_id"},
		resourceCase{"create missing type", http.MethodPost, p, `{"name":"a","company_id":1}`, 422, "contact_type_id"},
		resourceCase{"create bad email", http.MethodPost, p, `{"name":"a","company_id":1,"contact_type_id":1,"email":"x"}`, 422, "email"},
		resourceCase{"bad is_helpfull filter", http.MethodGet, p + "?is_helpfull=x", "", 422, "is_helpfull"},
	))
}

func TestEmployeeRoutes(t *testing.T) {
	const p = "/api/employees"
	const valid = `"first_name":"test","email":"emp@user.com","password":"test@1234"`
	requireAuth(t, p)
	runResourceCases(t, append(commonCases(p),
		resourceCase{"create missing company", http.MethodPost, p, `{` + valid + `}`, 422, "company_id"},
		resourceCase{"create missing password", http.MethodPost, p, `{"first_name":"a","email":"a@b.com","company_id":1}`, 422, "password"},
		resourceCase{"create bad lot", http.MethodPost, p, `{` + valid + `,"company_id":1,"lot_id":0}`, 422, "lot_id"},
		resourceCase{"create bad dob", http.MethodPost, p, `{` + valid + `,"company_id":1,"date_of_birth":"31-02-1999"}`, 422, "date_of_birth"},
		resourceCase{"update short password", http.MethodPatch, p + "/1", `{"password":"x"}`, 422, "password"},
		resourceCase{"bad lot filter", http.MethodGet, p + "?lot_id=0", "", 422, "lot_id"},
	))
}

func TestVerificationRoutes(t *testing.T) {
	for _, kind := range []string{"identity", "education", "address", "pcc", "employment", "reference"} {
		p := "/api/" + kind + "-verifications"
		t.Run(kind, func(t *testing.T) {
			requireAuth(t, p)
			runResourceCases(t, append(commonCases(p)[:2], // id checks; verifications have no is_active
				resourceCase{"create missing status", http.MethodPost, p, `{"employee_id":1}`, 422, "verification_status_id"},
				resourceCase{"create missing employee", http.MethodPost, p, `{"verification_status_id":1}`, 422, "employee_id"},
				resourceCase{"create bad initiated_at", http.MethodPost, p, `{"verification_status_id":1,"employee_id":1,"initiated_at":"02-11-2026"}`, 422, "initiated_at"},
				resourceCase{"update bad employee", http.MethodPatch, p + "/1", `{"employee_id":0}`, 422, "employee_id"},
				resourceCase{"bad is_initiated filter", http.MethodGet, p + "?is_initiated=x", "", 422, "is_initiated"},
			))
		})
	}
}

func longString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}
