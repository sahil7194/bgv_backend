package routes

import (
	"fmt"
	"net/http"
	"testing"
)

// Dashboard summary, recent verifications, employee check progress and search.
func TestDashboardAPI(t *testing.T) {
	a := newAPI(t)
	acme := newCompany(a, "Acme Test Ltd")
	globex := newCompany(a, "Globex")
	lotA := a.createID("/api/lots", map[string]any{"name": "Lot A", "company_id": acme})
	emp := func(first, last string, company, lot int) int {
		body := map[string]any{"first_name": first, "last_name": last, "email": first + "@demo.test", "mobile": "987654320" + fmt.Sprint(len(first)), "company_id": company}
		if lot > 0 {
			body["lot_id"] = lot
		}
		return a.createID("/api/employees", body)
	}
	asha, meera, other := emp("asha", "Rao", acme, lotA), emp("meera", "Iyer", acme, 0), emp("zed", "Smith", globex, 0)

	status := func(title, typ string) int {
		return a.createID("/api/verification-statuses", map[string]any{"title": title, "type": typ})
	}
	fresh, working, hold, insuff := status("New", "pending"), status("In Progress", "in_progress"), status("On Hold", "on_hold"), status("Insufficiency Raised", "insufficient")
	clear, discrepancy := status("Verified Clear", "closed"), status("Major Discrepancy", "closed")

	check := func(kind string, employee, st int, initiated string) int {
		body := map[string]any{"employee_id": employee, "verification_status_id": st}
		if initiated != "" {
			body["initiated_at"] = initiated
		}
		return a.createID("/api/"+kind+"-verifications", body)
	}
	check("identity", asha, clear, "2026-12-01T10:00:00")
	check("identity", meera, clear, "2026-12-02T10:00:00")
	check("education", asha, working, "2026-12-03T10:00:00")
	check("address", asha, hold, "2026-12-04T10:00:00")
	addr := check("address", meera, insuff, "2026-12-11T09:17:24")
	check("icr", other, discrepancy, "2026-12-05T10:00:00")
	check("document", other, fresh, "")

	t.Run("summary", func(t *testing.T) {
		a.t = t
		r := a.get("/api/dashboard/summary").status(http.StatusOK)
		r.expect("employees", 3).expect("companies", 2).expect("cleared", 2).expect("initiated", 1).
			expect("in_progress", 2).expect("insufficient", 1).expect("discrepancies", 1)
		byType := r.obj()["by_type"].([]any)
		want := []string{"identity", "education", "address", "icr", "pcc", "employment", "reference", "document"}
		if len(byType) != len(want) {
			t.Fatalf("by_type has %d entries, want 8", len(byType))
		}
		for i, k := range want {
			if byType[i].(map[string]any)["type"] != k {
				t.Fatalf("by_type[%d] = %v, want %s", i, byType[i], k)
			}
		}
		if id := byType[0].(map[string]any); id["cleared"] != 2.0 || id["total"] != 2.0 {
			t.Fatalf("identity = %v", id)
		}
		if pcc := byType[4].(map[string]any); pcc["cleared"] != 0.0 || pcc["total"] != 0.0 {
			t.Fatalf("pcc = %v", pcc)
		}

		a.get(fmt.Sprintf("/api/dashboard/summary?company_id=%d", acme)).status(http.StatusOK).
			expect("employees", 2).expect("companies", 1).expect("cleared", 2).expect("discrepancies", 0)
		a.get(fmt.Sprintf("/api/dashboard/summary?lot_id=%d", lotA)).status(http.StatusOK).
			expect("employees", 1).expect("companies", 1).expect("cleared", 1).expect("in_progress", 2)
		a.get("/api/dashboard/summary?company_id=x").status(http.StatusUnprocessableEntity).fieldError("company_id")
	})

	t.Run("recent", func(t *testing.T) {
		a.t = t
		items := a.get("/api/verifications/recent").status(http.StatusOK).list()
		if len(items) != 6 {
			t.Fatalf("default limit: got %d items, want 6", len(items))
		}
		// No initiated_at: falls back to created_at (now), so it is the newest.
		if items[0]["type"] != "document" || items[0]["initiated_at"] != nil || items[0]["client_review"] != nil {
			t.Fatalf("newest = %v", items[0])
		}
		first := items[1]
		if first["type"] != "address" || int(first["id"].(float64)) != addr {
			t.Fatalf("second newest = %v", first)
		}
		if dig(t, first, "employee.company.name") != "Acme Test Ltd" || dig(t, first, "employee.first_name") != "meera" ||
			dig(t, first, "verification_status.name") != "Insufficiency Raised" || first["initiated_at"] != "2026-12-11T09:17:24" {
			t.Fatalf("newest record shape = %v", first)
		}
		if first["employee"].(map[string]any)["lot"] != nil {
			t.Fatalf("employee without lot: lot = %v", first["employee"].(map[string]any)["lot"])
		}

		lotItems := a.get(fmt.Sprintf("/api/verifications/recent?lot_id=%d&limit=50", lotA)).status(http.StatusOK).list()
		if len(lotItems) != 3 || dig(t, lotItems[0], "employee.lot.name") != "Lot A" {
			t.Fatalf("lot filter = %v", lotItems)
		}
		a.get("/api/verifications/recent?limit=51").status(http.StatusUnprocessableEntity).fieldError("limit")
	})

	t.Run("employee progress", func(t *testing.T) {
		a.t = t
		r := a.get(fmt.Sprintf("/api/employees/%d/verification-progress", asha)).status(http.StatusOK)
		r.expect("identity.cleared", 1).expect("identity.total", 1).
			expect("address.cleared", 0).expect("address.total", 1).expect("document.total", 0)
		if len(r.obj()) != 8 {
			t.Fatalf("progress has %d types, want 8", len(r.obj()))
		}
		a.get("/api/employees/999999/verification-progress").status(http.StatusNotFound)
	})

	t.Run("search", func(t *testing.T) {
		a.t = t
		r := a.get("/api/search?q=ACME").status(http.StatusOK)
		if c := r.obj()["companies"].([]any); len(c) != 1 || c[0].(map[string]any)["name"] != "Acme Test Ltd" {
			t.Fatalf("companies = %v", c)
		}
		emps := a.get("/api/search?q=asha%20rao").status(http.StatusOK).obj()["employees"].([]any)
		if len(emps) != 1 || dig(t, emps[0].(map[string]any), "name") != "asha Rao" || dig(t, emps[0].(map[string]any), "company.id") != acme {
			t.Fatalf("employees = %v", emps)
		}
		lots := a.get("/api/search?q=lot").status(http.StatusOK).obj()["lots"].([]any)
		if len(lots) != 1 || dig(t, lots[0].(map[string]any), "company.name") != "Acme Test Ltd" {
			t.Fatalf("lots = %v", lots)
		}
		if e := a.get("/api/search?q=100%25").status(http.StatusOK).obj()["employees"].([]any); len(e) != 0 {
			t.Fatalf("%% must match literally, got %v", e)
		}
		a.get("/api/search?q=a").status(http.StatusUnprocessableEntity).fieldError("q")
		a.get("/api/search").status(http.StatusUnprocessableEntity).fieldError("q")
	})
}
