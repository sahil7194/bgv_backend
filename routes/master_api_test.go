package routes

import (
	"fmt"
	"net/http"
	"testing"
)

// testNameOnlyCRUD covers teams, countries, address types and contact types.
func testNameOnlyCRUD(t *testing.T, prefix string, maxLen int) {
	a := newAPI(t)

	t.Run("create", func(t *testing.T) {
		a.t = t
		r := a.post(prefix, map[string]any{"name": "Alpha", "is_active": true}).status(http.StatusCreated)
		r.expect("name", "Alpha").expect("is_active", true)
		if r.obj()["created_at"] == "" || r.obj()["updated_at"] == "" {
			t.Fatal("timestamps missing")
		}
		a.post(prefix, map[string]any{"name": "Beta", "is_active": false}).status(http.StatusCreated).expect("is_active", false)
		a.post(prefix, map[string]any{"name": "  Gamma  "}).status(http.StatusCreated).expect("name", "Gamma").expect("is_active", true)
	})

	t.Run("create validation", func(t *testing.T) {
		a.t = t
		a.post(prefix, map[string]any{"is_active": true}).status(http.StatusUnprocessableEntity).fieldError("name")
		a.post(prefix, map[string]any{"name": ""}).status(http.StatusUnprocessableEntity).fieldError("name")
		a.post(prefix, map[string]any{"name": longString(maxLen + 1)}).status(http.StatusUnprocessableEntity).fieldError("name")
		a.post(prefix, "{").status(http.StatusBadRequest)
	})

	t.Run("list, filter and paginate", func(t *testing.T) {
		a.t = t
		if got := a.get(prefix).status(http.StatusOK).total(); got != 3 {
			t.Fatalf("total = %d, want 3", got)
		}
		if got := a.get(prefix + "?is_active=false").status(http.StatusOK).total(); got != 1 {
			t.Fatalf("inactive total = %d, want 1", got)
		}
		r := a.get(prefix + "?search=alp").status(http.StatusOK)
		if r.total() != 1 || r.list()[0]["name"] != "Alpha" {
			t.Fatalf("search returned %v", r.list())
		}
		r = a.get(prefix + "?per_page=2&page=2").status(http.StatusOK)
		meta := r.Body["meta"].(map[string]any)
		if len(r.list()) != 1 || meta["last_page"].(float64) != 2 || meta["page"].(float64) != 2 {
			t.Fatalf("pagination: %d items, meta %v", len(r.list()), meta)
		}
		a.get(prefix + "?per_page=0").status(http.StatusUnprocessableEntity).fieldError("per_page")
	})

	t.Run("show", func(t *testing.T) {
		a.t = t
		a.get(prefix+"/1").status(http.StatusOK).expect("id", 1).expect("name", "Alpha")
		a.get(prefix + "/9999").status(http.StatusNotFound)
		a.get(prefix + "/abc").status(http.StatusBadRequest)
	})

	t.Run("update", func(t *testing.T) {
		a.t = t
		a.put(prefix+"/1", map[string]any{"name": "Alpha 2"}).status(http.StatusOK).expect("name", "Alpha 2").expect("is_active", true)
		a.patch(prefix+"/1", map[string]any{"is_active": false}).status(http.StatusOK).expect("name", "Alpha 2").expect("is_active", false)
		a.get(prefix+"/1").status(http.StatusOK).expect("is_active", false)
		a.patch(prefix+"/1", map[string]any{"name": longString(maxLen + 1)}).status(http.StatusUnprocessableEntity).fieldError("name")
		a.put(prefix+"/9999", map[string]any{"name": "x"}).status(http.StatusNotFound)
	})

	t.Run("delete", func(t *testing.T) {
		a.t = t
		a.delete(prefix + "/1").status(http.StatusOK)
		a.get(prefix + "/1").status(http.StatusNotFound)
		a.delete(prefix + "/1").status(http.StatusNotFound)
	})

	t.Run("requires auth", func(t *testing.T) {
		a.t = t
		a.call(http.MethodGet, prefix, nil, false).status(http.StatusUnauthorized)
	})
}

func TestTeamsAPI(t *testing.T)        { testNameOnlyCRUD(t, "/api/teams", 150) }
func TestCountriesAPI(t *testing.T)    { testNameOnlyCRUD(t, "/api/countries", 150) }
func TestAddressTypesAPI(t *testing.T) { testNameOnlyCRUD(t, "/api/address-types", 100) }
func TestContactTypesAPI(t *testing.T) { testNameOnlyCRUD(t, "/api/contact-types", 100) }

// childSpec describes a master table that belongs to a parent.
type childSpec struct {
	prefix    string // "/api/levels"
	parent    string // "team": request key "team_id", response key "team"
	newParent func(a *api, name string) int
}

// testChildCRUD covers levels, states, districts, talukas and lots.
func testChildCRUD(t *testing.T, s childSpec) {
	a := newAPI(t)
	key := s.parent + "_id"
	p1 := s.newParent(a, "Parent One")
	p2 := s.newParent(a, "Parent Two")

	t.Run("create nests parent", func(t *testing.T) {
		a.t = t
		a.post(s.prefix, map[string]any{"name": "Child A", key: p1}).status(http.StatusCreated).
			expect("name", "Child A").expect(s.parent+".id", p1).expect(s.parent+".name", "Parent One").expect("is_active", true)
		// the contract sometimes sends ids as strings
		a.post(s.prefix, map[string]any{"name": "Child B", key: fmt.Sprint(p2), "is_active": false}).status(http.StatusCreated).
			expect(s.parent+".id", p2).expect("is_active", false)
	})

	t.Run("create validation", func(t *testing.T) {
		a.t = t
		a.post(s.prefix, map[string]any{"name": "x"}).status(http.StatusUnprocessableEntity).fieldError(key)
		a.post(s.prefix, map[string]any{key: p1}).status(http.StatusUnprocessableEntity).fieldError("name")
		a.post(s.prefix, map[string]any{"name": "x", key: 9999}).status(http.StatusUnprocessableEntity).fieldError(key)
	})

	t.Run("list filters by parent", func(t *testing.T) {
		a.t = t
		r := a.get(fmt.Sprintf("%s?%s=%d", s.prefix, key, p1)).status(http.StatusOK)
		if r.total() != 1 || dig(t, r.list()[0], s.parent+".name") != "Parent One" {
			t.Fatalf("filter by parent returned %v", r.list())
		}
		if got := a.get(s.prefix + "?is_active=true").status(http.StatusOK).total(); got != 1 {
			t.Fatalf("active total = %d, want 1", got)
		}
	})

	t.Run("show and update", func(t *testing.T) {
		a.t = t
		a.get(s.prefix+"/1").status(http.StatusOK).expect("name", "Child A")
		a.patch(s.prefix+"/1", map[string]any{key: p2}).status(http.StatusOK).expect(s.parent+".id", p2).expect("name", "Child A")
		a.put(s.prefix+"/1", map[string]any{"name": "Child A2", "is_active": false}).status(http.StatusOK).
			expect("name", "Child A2").expect("is_active", false).expect(s.parent+".id", p2)
		a.patch(s.prefix+"/1", map[string]any{key: 9999}).status(http.StatusUnprocessableEntity).fieldError(key)
		a.get(s.prefix + "/9999").status(http.StatusNotFound)
	})

	t.Run("delete", func(t *testing.T) {
		a.t = t
		a.delete(s.prefix + "/1").status(http.StatusOK)
		a.get(s.prefix + "/1").status(http.StatusNotFound)
		a.delete(s.prefix + "/9999").status(http.StatusNotFound)
	})
}

func newTeam(a *api, name string) int { return a.createID("/api/teams", map[string]any{"name": name}) }
func newCountry(a *api, name string) int {
	return a.createID("/api/countries", map[string]any{"name": name})
}
func newState(a *api, name string) int {
	return a.createID("/api/states", map[string]any{"name": name, "country_id": newCountry(a, name+" Country")})
}
func newDistrict(a *api, name string) int {
	return a.createID("/api/districts", map[string]any{"name": name, "state_id": newState(a, name+" State")})
}
func newCompany(a *api, name string) int {
	return a.createID("/api/companies", map[string]any{"name": name})
}

func TestLevelsAPI(t *testing.T) {
	testChildCRUD(t, childSpec{prefix: "/api/levels", parent: "team", newParent: newTeam})
}

func TestStatesAPI(t *testing.T) {
	testChildCRUD(t, childSpec{prefix: "/api/states", parent: "country", newParent: newCountry})
}

func TestDistrictsAPI(t *testing.T) {
	testChildCRUD(t, childSpec{prefix: "/api/districts", parent: "state", newParent: newState})
}

func TestTalukasAPI(t *testing.T) {
	testChildCRUD(t, childSpec{prefix: "/api/talukas", parent: "district", newParent: newDistrict})
}

func TestLotsAPI(t *testing.T) {
	testChildCRUD(t, childSpec{prefix: "/api/lots", parent: "company", newParent: newCompany})
}

// A parent that still has children cannot be deleted.
func TestDeleteReferencedParentConflicts(t *testing.T) {
	a := newAPI(t)
	team := newTeam(a, "Ops")
	level := a.createID("/api/levels", map[string]any{"name": "L1", "team_id": team})

	a.delete(a.path("/api/teams", team)).status(http.StatusConflict)
	a.delete(a.path("/api/levels", level)).status(http.StatusOK)
	a.delete(a.path("/api/teams", team)).status(http.StatusOK)
}
