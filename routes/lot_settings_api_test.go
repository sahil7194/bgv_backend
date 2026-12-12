package routes

import (
	"net/http"
	"testing"
)

// Lot settings: a free-form JSON object stored as JSONB, set on create and
// replaced on update; other child tables ignore a settings field.
func TestLotSettingsAPI(t *testing.T) {
	a := newAPI(t)
	company := newCompany(a, "Acme")
	settings := map[string]any{"verifications": map[string]any{
		"education_verification": map[string]any{"count": 2, "price": 20},
		"identity_verification":  map[string]any{"count": 1, "price": 590},
	}}

	r := a.post("/api/lots", map[string]any{"name": "Lot A", "company_id": company, "settings": settings}).status(http.StatusCreated)
	r.expect("settings.verifications.education_verification.count", 2).
		expect("settings.verifications.identity_verification.price", 590)
	id := r.id()

	a.get(a.path("/api/lots", id)).status(http.StatusOK).expect("settings.verifications.education_verification.price", 20)

	// Without settings: defaults to {} and an update without settings keeps them.
	plain := a.post("/api/lots", map[string]any{"name": "Lot B", "company_id": company}).status(http.StatusCreated)
	if s, ok := plain.obj()["settings"].(map[string]any); !ok || len(s) != 0 {
		t.Fatalf("default settings = %v, want {}", plain.obj()["settings"])
	}
	a.patch(a.path("/api/lots", id), map[string]any{"name": "Lot A2"}).status(http.StatusOK).
		expect("name", "Lot A2").expect("settings.verifications.identity_verification.count", 1)

	// Sending settings replaces the whole object; any check names are allowed.
	r = a.put(a.path("/api/lots", id), map[string]any{"settings": map[string]any{
		"verifications": map[string]any{"pcc_verification": map[string]any{"count": 3, "price": 150.5}},
		"notes":         "custom keys are kept",
	}}).status(http.StatusOK)
	r.expect("settings.verifications.pcc_verification.price", 150.5).expect("settings.notes", "custom keys are kept")
	if dig(t, r.obj(), "settings.verifications.education_verification") != nil {
		t.Fatalf("settings were merged, want replaced: %v", r.obj()["settings"])
	}

	list := a.get("/api/lots?search=Lot%20A2").status(http.StatusOK).list()
	if len(list) != 1 || dig(t, list[0], "settings.verifications.pcc_verification.count") != 3 {
		t.Fatalf("list settings = %v", list)
	}

	bad := func(settings any, field string) {
		t.Helper()
		a.patch(a.path("/api/lots", id), map[string]any{"settings": settings}).status(http.StatusUnprocessableEntity).fieldError(field)
	}
	bad([]any{1, 2}, "settings")
	bad("x", "settings")
	bad(map[string]any{"verifications": []any{}}, "settings.verifications")
	bad(map[string]any{"verifications": map[string]any{"x": 5}}, "settings.verifications.x")
	bad(map[string]any{"verifications": map[string]any{"x": map[string]any{"count": 1.5}}}, "settings.verifications.x.count")
	bad(map[string]any{"verifications": map[string]any{"x": map[string]any{"count": -1}}}, "settings.verifications.x.count")
	bad(map[string]any{"verifications": map[string]any{"x": map[string]any{"price": "20"}}}, "settings.verifications.x.price")

	// Other child tables have no settings.
	level := a.post("/api/levels", map[string]any{"name": "L1", "team_id": newTeam(a, "T"), "settings": settings}).status(http.StatusCreated)
	if hasKey(level.obj(), "settings") {
		t.Fatalf("level response has settings: %v", level.obj())
	}
}
