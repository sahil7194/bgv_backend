package routes

import (
	"fmt"
	"net/http"
	"testing"
)

func TestContactsAPI(t *testing.T) {
	a := newAPI(t)
	const p = "/api/contacts"
	company := newCompany(a, "Acme")
	company2 := newCompany(a, "Globex")
	hr := a.createID("/api/contact-types", map[string]any{"name": "HR"})
	var id int

	t.Run("create with contract payload", func(t *testing.T) {
		a.t = t
		r := a.post(p, map[string]any{
			"name": "test name", "email": "Test@User.com", "company_id": company,
			"contact_type_id": hr, "is_helpfull": true, "is_active": true,
		}).status(http.StatusCreated)
		r.expect("name", "test name").expect("email", "test@user.com").expect("company.name", "Acme").
			expect("contact_type.name", "HR").expect("is_helpfull", true).expect("is_active", true)
		id = r.id()
		a.post(p, map[string]any{"name": "Other", "company_id": company2, "contact_type_id": hr}).status(http.StatusCreated).
			expect("is_helpfull", false).expect("email", nil)
	})

	t.Run("create validation", func(t *testing.T) {
		a.t = t
		a.post(p, map[string]any{"company_id": company, "contact_type_id": hr}).status(http.StatusUnprocessableEntity).fieldError("name")
		a.post(p, map[string]any{"name": "x", "contact_type_id": hr}).status(http.StatusUnprocessableEntity).fieldError("company_id")
		a.post(p, map[string]any{"name": "x", "company_id": company}).status(http.StatusUnprocessableEntity).fieldError("contact_type_id")
		a.post(p, map[string]any{"name": "x", "company_id": company, "contact_type_id": hr, "email": "bad"}).
			status(http.StatusUnprocessableEntity).fieldError("email")
		a.post(p, map[string]any{"name": "x", "company_id": 9999, "contact_type_id": hr}).
			status(http.StatusUnprocessableEntity).fieldError("company_id")
	})

	t.Run("list and filter", func(t *testing.T) {
		a.t = t
		if got := a.get(p).status(http.StatusOK).total(); got != 2 {
			t.Fatalf("total = %d, want 2", got)
		}
		if got := a.get(fmt.Sprintf("%s?company_id=%d", p, company)).total(); got != 1 {
			t.Fatalf("company filter = %d, want 1", got)
		}
		if got := a.get(p + "?is_helpfull=true").total(); got != 1 {
			t.Fatalf("is_helpfull filter = %d, want 1", got)
		}
		if got := a.get(fmt.Sprintf("%s?contact_type_id=%d", p, hr)).total(); got != 2 {
			t.Fatalf("contact type filter = %d, want 2", got)
		}
	})

	t.Run("show, update, delete", func(t *testing.T) {
		a.t = t
		a.get(a.path(p, id)).status(http.StatusOK).expect("company.id", company)
		a.patch(a.path(p, id), map[string]any{"company_id": company2, "is_helpfull": false, "is_active": false}).status(http.StatusOK).
			expect("company.name", "Globex").expect("is_helpfull", false).expect("is_active", false).expect("name", "test name")
		a.delete(a.path("/api/contact-types", hr)).status(http.StatusConflict)
		a.delete(a.path(p, id)).status(http.StatusOK)
		a.get(a.path(p, id)).status(http.StatusNotFound)
	})
}
