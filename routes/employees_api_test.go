package routes

import (
	"fmt"
	"net/http"
	"testing"
)

func TestEmployeesAPI(t *testing.T) {
	a := newAPI(t)
	const p = "/api/employees"
	company := newCompany(a, "Acme")
	company2 := newCompany(a, "Globex")
	lot := a.createID("/api/lots", map[string]any{"name": "Lot A", "company_id": company})
	lot2 := a.createID("/api/lots", map[string]any{"name": "Lot B", "company_id": company2})

	contractEmployee := map[string]any{
		"first_name": "test", "last_name": "test", "gender": "male", "date_of_birth": "30-08-1999",
		"email": "test@user.com", "mobile": 1234567890, "password": "test@123x", "is_active": true,
		"company_id": company, "lot_id": lot,
	}
	var id int

	t.Run("create with contract payload", func(t *testing.T) {
		a.t = t
		r := a.post(p, contractEmployee).status(http.StatusCreated)
		r.expect("first_name", "test").expect("email", "test@user.com").expect("mobile", "1234567890").
			expect("date_of_birth", "30-08-1999").expect("company.name", "Acme").expect("lot.name", "Lot A")
		if hasKey(r.obj(), "password") {
			t.Fatal("response leaks password")
		}
		id = r.id()
		a.post(p, map[string]any{"first_name": "NoLot", "email": "nolot@user.com", "password": "nolot@123", "company_id": company2}).
			status(http.StatusCreated).expect("lot", nil)
	})

	t.Run("create validation", func(t *testing.T) {
		a.t = t
		a.post(p, with(contractEmployee, "email", "TEST@user.com")).status(http.StatusConflict).fieldError("email")
		a.post(p, with(contractEmployee, "email", "x@user.com", "company_id", nil)).status(http.StatusUnprocessableEntity).fieldError("company_id")
		a.post(p, with(contractEmployee, "email", "x@user.com", "password", nil)).status(http.StatusUnprocessableEntity).fieldError("password")
		a.post(p, with(contractEmployee, "email", "x@user.com", "date_of_birth", "31-02-1999")).status(http.StatusUnprocessableEntity).fieldError("date_of_birth")
		a.post(p, with(contractEmployee, "email", "x@user.com", "lot_id", lot2)).status(http.StatusUnprocessableEntity).fieldError("lot_id")
		a.post(p, with(contractEmployee, "email", "x@user.com", "company_id", 9999, "lot_id", nil)).status(http.StatusUnprocessableEntity).fieldError("company_id")
	})

	t.Run("list and filter", func(t *testing.T) {
		a.t = t
		if got := a.get(p).status(http.StatusOK).total(); got != 2 {
			t.Fatalf("total = %d, want 2", got)
		}
		r := a.get(fmt.Sprintf("%s?company_id=%d&lot_id=%d", p, company, lot)).status(http.StatusOK)
		if r.total() != 1 || hasKey(r.list()[0], "password") {
			t.Fatalf("filter: %v", r.list())
		}
		if got := a.get(p + "?search=nolot").total(); got != 1 {
			t.Fatalf("search = %d, want 1", got)
		}
	})

	t.Run("update", func(t *testing.T) {
		a.t = t
		a.patch(a.path(p, id), map[string]any{"company_id": company2, "lot_id": lot2, "first_name": "Moved"}).status(http.StatusOK).
			expect("company.name", "Globex").expect("lot.name", "Lot B").expect("first_name", "Moved")
		// moving company while keeping a lot from the old company is rejected and rolled back
		a.patch(a.path(p, id), map[string]any{"company_id": company}).status(http.StatusUnprocessableEntity).fieldError("lot_id")
		a.get(a.path(p, id)).status(http.StatusOK).expect("company.id", company2)
		a.patch(a.path(p, id), map[string]any{"password": "x"}).status(http.StatusUnprocessableEntity).fieldError("password")
		a.patch(a.path(p, id), map[string]any{"password": "new@pass12", "is_active": false}).status(http.StatusOK).expect("is_active", false)
		a.put(p+"/9999", map[string]any{"first_name": "x"}).status(http.StatusNotFound)
	})

	t.Run("delete", func(t *testing.T) {
		a.t = t
		a.delete(a.path("/api/lots", lot2)).status(http.StatusConflict)
		a.delete(a.path(p, id)).status(http.StatusOK)
		a.get(a.path(p, id)).status(http.StatusNotFound)
		a.delete(a.path("/api/lots", lot2)).status(http.StatusOK)
	})
}
