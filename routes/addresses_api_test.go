package routes

import (
	"fmt"
	"net/http"
	"testing"
)

// geo is a country > state > district > taluka chain plus an address type.
type geo struct {
	addressType, country, state, district, taluka int
}

func newGeo(a *api, prefix string) geo {
	var g geo
	g.addressType = a.createID("/api/address-types", map[string]any{"name": prefix + " Type"})
	g.country = a.createID("/api/countries", map[string]any{"name": prefix + " Country"})
	g.state = a.createID("/api/states", map[string]any{"name": prefix + " State", "country_id": g.country})
	g.district = a.createID("/api/districts", map[string]any{"name": prefix + " District", "state_id": g.state})
	g.taluka = a.createID("/api/talukas", map[string]any{"name": prefix + " Taluka", "district_id": g.district})
	return g
}

// payload is the contract's address body for this chain.
func (g geo) payload() map[string]any {
	return map[string]any{
		"address_type_id": fmt.Sprint(g.addressType), "line_one": "bcjd cekn", "line_two": "bcjd cekn",
		"pin_code": "1234456", "is_active": true,
		"country_id": g.country, "state_id": g.state, "district_id": g.district, "taluka_id": g.taluka,
	}
}

func with(m map[string]any, kv ...any) map[string]any {
	out := make(map[string]any, len(m)+len(kv)/2)
	for k, v := range m {
		out[k] = v
	}
	for i := 0; i < len(kv); i += 2 {
		out[kv[i].(string)] = kv[i+1]
	}
	return out
}

func TestAddressesAPI(t *testing.T) {
	a := newAPI(t)
	const p = "/api/addresses"
	in, other := newGeo(a, "IN"), newGeo(a, "NP")
	var id int

	t.Run("create nests every relation", func(t *testing.T) {
		a.t = t
		r := a.post(p, in.payload()).status(http.StatusCreated)
		r.expect("line_one", "bcjd cekn").expect("pin_code", "1234456").
			expect("address_type.name", "IN Type").expect("country.name", "IN Country").expect("state.name", "IN State").
			expect("district.name", "IN District").expect("taluka.name", "IN Taluka")
		id = r.id()
		r = a.post(p, map[string]any{"address_type_id": in.addressType, "line_one": "only line"}).status(http.StatusCreated)
		if r.obj()["country"] != nil || r.obj()["taluka"] != nil {
			t.Fatalf("missing relations should be null: %v", r.obj())
		}
	})

	t.Run("create validation", func(t *testing.T) {
		a.t = t
		a.post(p, map[string]any{"line_one": "x"}).status(http.StatusUnprocessableEntity).fieldError("address_type_id")
		a.post(p, map[string]any{"address_type_id": in.addressType}).status(http.StatusUnprocessableEntity).fieldError("line_one")
		a.post(p, with(in.payload(), "pin_code", "12ab")).status(http.StatusUnprocessableEntity).fieldError("pin_code")
		a.post(p, with(in.payload(), "taluka_id", 9999)).status(http.StatusUnprocessableEntity).fieldError("taluka_id")
	})

	t.Run("rejects mismatched hierarchy", func(t *testing.T) {
		a.t = t
		a.post(p, with(in.payload(), "country_id", other.country)).status(http.StatusUnprocessableEntity).fieldError("state_id")
		a.post(p, with(in.payload(), "state_id", other.state)).status(http.StatusUnprocessableEntity).fieldError("district_id")
		a.post(p, with(in.payload(), "taluka_id", other.taluka)).status(http.StatusUnprocessableEntity).fieldError("taluka_id")
		a.patch(a.path(p, id), map[string]any{"country_id": other.country}).status(http.StatusUnprocessableEntity).fieldError("state_id")
		// the failed update was rolled back
		a.get(a.path(p, id)).status(http.StatusOK).expect("country.id", in.country)
	})

	t.Run("list and filter", func(t *testing.T) {
		a.t = t
		if got := a.get(p).status(http.StatusOK).total(); got != 2 {
			t.Fatalf("total = %d, want 2", got)
		}
		if got := a.get(fmt.Sprintf("%s?taluka_id=%d", p, in.taluka)).status(http.StatusOK).total(); got != 1 {
			t.Fatalf("taluka filter total = %d, want 1", got)
		}
		if got := a.get(p + "?search=only").status(http.StatusOK).total(); got != 1 {
			t.Fatalf("search total = %d, want 1", got)
		}
	})

	t.Run("update whole chain", func(t *testing.T) {
		a.t = t
		a.put(a.path(p, id), with(other.payload(), "line_one", "moved")).status(http.StatusOK).
			expect("line_one", "moved").expect("taluka.name", "NP Taluka").expect("line_two", "bcjd cekn")
		a.patch(a.path(p, id), map[string]any{"is_active": false}).status(http.StatusOK).expect("is_active", false)
		a.put(p+"/9999", map[string]any{"line_one": "x"}).status(http.StatusNotFound)
	})

	t.Run("delete", func(t *testing.T) {
		a.t = t
		a.delete(a.path(p, id)).status(http.StatusOK)
		a.get(a.path(p, id)).status(http.StatusNotFound)
	})
}
