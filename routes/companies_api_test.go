package routes

import (
	"context"
	"net/http"
	"testing"
)

func TestCompaniesAPI(t *testing.T) {
	a := newAPI(t)
	const p = "/api/companies"
	in, other := newGeo(a, "IN"), newGeo(a, "NP")
	var id, registeredID int

	t.Run("create with contract payload", func(t *testing.T) {
		a.t = t
		r := a.post(p, map[string]any{
			"name": "tst", "offical_name": "offical company name", "website": "www.test.com", "is_active": true,
			"registered_address": in.payload(), "corporate_address": other.payload(),
		}).status(http.StatusCreated)
		r.expect("name", "tst").expect("official_name", "offical company name").expect("website", "www.test.com").
			expect("registered_address.state.name", "IN State").expect("registered_address.address_type.name", "IN Type").
			expect("corporate_address.taluka.name", "NP Taluka")
		id = r.id()
		registeredID = dig(t, r.obj(), "registered_address.id").(int)
	})

	t.Run("create without addresses", func(t *testing.T) {
		a.t = t
		r := a.post(p, map[string]any{"name": "Bare", "official_name": "Bare Ltd"}).status(http.StatusCreated)
		if r.obj()["registered_address"] != nil || r.obj()["corporate_address"] != nil {
			t.Fatalf("addresses should be null: %v", r.obj())
		}
		r.expect("official_name", "Bare Ltd")
	})

	t.Run("create validation is atomic", func(t *testing.T) {
		a.t = t
		a.post(p, map[string]any{"website": "x"}).status(http.StatusUnprocessableEntity).fieldError("name")
		a.post(p, map[string]any{"name": "x", "registered_address": map[string]any{"line_one": "x"}}).
			status(http.StatusUnprocessableEntity).fieldError("registered_address.address_type_id")
		a.post(p, map[string]any{"name": "x", "corporate_address": with(in.payload(), "state_id", other.state)}).
			status(http.StatusUnprocessableEntity).fieldError("corporate_address.state_id")
		a.post(p, map[string]any{"name": "x", "registered_address": in.payload(), "corporate_address": with(in.payload(), "taluka_id", 9999)}).
			status(http.StatusUnprocessableEntity)
		// nothing from the failed creates was kept
		if got := a.get(p).total(); got != 2 {
			t.Fatalf("companies = %d, want 2", got)
		}
		if got := a.get("/api/addresses").total(); got != 2 {
			t.Fatalf("addresses = %d, want 2", got)
		}
	})

	t.Run("list is flat", func(t *testing.T) {
		a.t = t
		r := a.get(p + "?search=tst").status(http.StatusOK)
		if r.total() != 1 || hasKey(r.list()[0], "registered_address") {
			t.Fatalf("list should be flat: %v", r.list())
		}
		if got := a.get(p + "?search=bare%20ltd").total(); got != 1 {
			t.Fatalf("search on official_name = %d, want 1", got)
		}
	})

	t.Run("show", func(t *testing.T) {
		a.t = t
		a.get(a.path(p, id)).status(http.StatusOK).expect("registered_address.country.name", "IN Country")
		a.get(p + "/9999").status(http.StatusNotFound)
	})

	t.Run("update edits existing address in place", func(t *testing.T) {
		a.t = t
		a.patch(a.path(p, id), map[string]any{"name": "Renamed", "registered_address": map[string]any{"line_one": "new line"}}).
			status(http.StatusOK).expect("name", "Renamed").expect("registered_address.id", registeredID).
			expect("registered_address.line_one", "new line").expect("registered_address.taluka.name", "IN Taluka")
	})

	t.Run("update adds a missing address", func(t *testing.T) {
		a.t = t
		bare := 2
		a.patch(a.path(p, bare), map[string]any{"corporate_address": map[string]any{"line_one": "x"}}).
			status(http.StatusUnprocessableEntity).fieldError("corporate_address.address_type_id")
		a.patch(a.path(p, bare), map[string]any{"corporate_address": in.payload()}).status(http.StatusOK).
			expect("corporate_address.state.name", "IN State")
	})

	t.Run("delete removes its addresses", func(t *testing.T) {
		a.t = t
		lot := a.createID("/api/lots", map[string]any{"name": "Lot", "company_id": id})
		a.delete(a.path(p, id)).status(http.StatusConflict)
		a.delete(a.path("/api/lots", lot)).status(http.StatusOK)
		a.delete(a.path(p, id)).status(http.StatusOK)
		a.get(a.path(p, id)).status(http.StatusNotFound)

		// both are soft-deleted: the rows stay, with deleted_at set
		for table, rowID := range map[string]int{"companies": id, "addresses": registeredID} {
			var deleted bool
			if err := testPool.QueryRow(context.Background(),
				`SELECT deleted_at IS NOT NULL FROM `+table+` WHERE id = $1`, rowID).Scan(&deleted); err != nil {
				t.Fatalf("%s row %d: %v", table, rowID, err)
			}
			if !deleted {
				t.Fatalf("%s row %d was not soft-deleted with the company", table, rowID)
			}
		}
	})
}
