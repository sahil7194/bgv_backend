package routes

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestSoftDelete(t *testing.T) {
	a := newAPI(t)
	ctx := context.Background()

	isSoftDeleted := func(t *testing.T, table string, id int) bool {
		t.Helper()
		var deleted bool
		if err := testPool.QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM `+table+` WHERE id = $1`, id).Scan(&deleted); err != nil {
			t.Fatalf("%s row %d: %v", table, id, err)
		}
		return deleted
	}

	t.Run("delete keeps the row and hides it everywhere", func(t *testing.T) {
		a.t = t
		team := newTeam(a, "Gone")
		before := a.get("/api/teams").status(http.StatusOK).total()

		a.delete(a.path("/api/teams", team)).status(http.StatusOK)
		if !isSoftDeleted(t, "teams", team) {
			t.Fatal("team row should still exist with deleted_at set")
		}
		a.get(a.path("/api/teams", team)).status(http.StatusNotFound)
		a.patch(a.path("/api/teams", team), map[string]any{"name": "Back"}).status(http.StatusNotFound)
		a.delete(a.path("/api/teams", team)).status(http.StatusNotFound)
		if got := a.get("/api/teams").status(http.StatusOK).total(); got != before-1 {
			t.Fatalf("list total = %d, want %d", got, before-1)
		}
	})

	t.Run("cannot point at a deleted record", func(t *testing.T) {
		a.t = t
		team := newTeam(a, "Old")
		live := newTeam(a, "Live")
		a.delete(a.path("/api/teams", team)).status(http.StatusOK)

		a.post("/api/levels", map[string]any{"name": "L", "team_id": team}).
			status(http.StatusUnprocessableEntity).fieldError("team_id")
		level := a.createID("/api/levels", map[string]any{"name": "L", "team_id": live})
		a.patch(a.path("/api/levels", level), map[string]any{"team_id": team}).
			status(http.StatusUnprocessableEntity).fieldError("team_id")
	})

	t.Run("in-use check ignores deleted children", func(t *testing.T) {
		a.t = t
		team := newTeam(a, "Parent")
		level := a.createID("/api/levels", map[string]any{"name": "Child", "team_id": team})
		a.delete(a.path("/api/teams", team)).status(http.StatusConflict)
		a.delete(a.path("/api/levels", level)).status(http.StatusOK)
		a.delete(a.path("/api/teams", team)).status(http.StatusOK)
	})

	t.Run("deleted user frees the email and cannot log in", func(t *testing.T) {
		a.t = t
		user := map[string]any{"first_name": "Re", "email": "reuse@user.com", "password": "reuse@1234"}
		first := a.createID("/api/users", user)
		a.delete(a.path("/api/users", first)).status(http.StatusOK)
		a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": "reuse@user.com", "password": "reuse@1234"}, false).
			status(http.StatusUnauthorized)

		second := a.createID("/api/users", user)
		if second == first {
			t.Fatal("expected a new row")
		}
		a.post("/api/users", user).status(http.StatusConflict).fieldError("email")
	})
}

func TestTrashActions(t *testing.T) {
	a := newAPI(t)
	ctx := context.Background()

	t.Run("trashed filter on lists", func(t *testing.T) {
		a.t = t
		live := newTeam(a, "Live")
		gone := newTeam(a, "Gone")
		a.delete(a.path("/api/teams", gone)).status(http.StatusOK)

		r := a.get("/api/teams?trashed=only").status(http.StatusOK)
		if r.total() != 1 || r.list()[0]["name"] != "Gone" || r.list()[0]["deleted_at"] == nil {
			t.Fatalf("trashed=only: %v", r.list())
		}
		if got := a.get("/api/teams?trashed=with").status(http.StatusOK).total(); got != 2 {
			t.Fatalf("trashed=with total = %d, want 2", got)
		}
		r = a.get("/api/teams").status(http.StatusOK)
		if r.total() != 1 || r.list()[0]["deleted_at"] != nil {
			t.Fatalf("default list: %v", r.list())
		}
		a.get(a.path("/api/teams", live)).status(http.StatusOK).expect("deleted_at", nil)
		a.get("/api/teams?trashed=yes").status(http.StatusUnprocessableEntity).fieldError("trashed")
	})

	t.Run("trashed child still shows its deleted parent", func(t *testing.T) {
		a.t = t
		team := newTeam(a, "Old team")
		level := a.createID("/api/levels", map[string]any{"name": "Old level", "team_id": team})
		a.delete(a.path("/api/levels", level)).status(http.StatusOK)
		a.delete(a.path("/api/teams", team)).status(http.StatusOK)

		r := a.get("/api/levels?trashed=only").status(http.StatusOK)
		if r.total() != 1 || dig(t, r.list()[0], "team.name") != "Old team" {
			t.Fatalf("trashed level should name its deleted team: %v", r.list())
		}
	})

	t.Run("restore", func(t *testing.T) {
		a.t = t
		team := newTeam(a, "Comeback")
		a.delete(a.path("/api/teams", team)).status(http.StatusOK)
		a.post(a.path("/api/teams", team)+"/restore", nil).status(http.StatusOK).
			expect("name", "Comeback").expect("deleted_at", nil)
		a.get(a.path("/api/teams", team)).status(http.StatusOK)

		a.post(a.path("/api/teams", team)+"/restore", nil).status(http.StatusConflict) // not deleted
		a.post("/api/teams/999999/restore", nil).status(http.StatusNotFound)
	})

	t.Run("restore needs a live parent", func(t *testing.T) {
		a.t = t
		team := newTeam(a, "Parent")
		level := a.createID("/api/levels", map[string]any{"name": "Child", "team_id": team})
		a.delete(a.path("/api/levels", level)).status(http.StatusOK)
		a.delete(a.path("/api/teams", team)).status(http.StatusOK)

		a.post(a.path("/api/levels", level)+"/restore", nil).status(http.StatusConflict).fieldError("team_id")
		a.post(a.path("/api/teams", team)+"/restore", nil).status(http.StatusOK)
		a.post(a.path("/api/levels", level)+"/restore", nil).status(http.StatusOK).expect("team.name", "Parent")
	})

	t.Run("restore refuses a reused email", func(t *testing.T) {
		a.t = t
		user := map[string]any{"first_name": "Dup", "email": "dup@user.com", "password": "dup@12345"}
		first := a.createID("/api/users", user)
		a.delete(a.path("/api/users", first)).status(http.StatusOK)
		a.createID("/api/users", user)
		a.post(a.path("/api/users", first)+"/restore", nil).status(http.StatusConflict).fieldError("email")
	})

	t.Run("force delete", func(t *testing.T) {
		a.t = t
		team := newTeam(a, "Doomed")
		a.delete(a.path("/api/teams", team)+"/force").status(http.StatusConflict) // must be soft-deleted first
		a.delete(a.path("/api/teams", team)).status(http.StatusOK)
		a.delete(a.path("/api/teams", team)+"/force").status(http.StatusOK)

		var n int
		if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM teams WHERE id = $1`, team).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatal("team row should be gone")
		}
		a.post(a.path("/api/teams", team)+"/restore", nil).status(http.StatusNotFound)
		a.delete(a.path("/api/teams", team)+"/force").status(http.StatusNotFound)
	})

	t.Run("force delete is blocked by soft-deleted children", func(t *testing.T) {
		a.t = t
		team := newTeam(a, "Holder")
		level := a.createID("/api/levels", map[string]any{"name": "Held", "team_id": team})
		a.delete(a.path("/api/levels", level)).status(http.StatusOK)
		a.delete(a.path("/api/teams", team)).status(http.StatusOK)

		a.delete(a.path("/api/teams", team)+"/force").status(http.StatusConflict)
		a.delete(a.path("/api/levels", level)+"/force").status(http.StatusOK)
		a.delete(a.path("/api/teams", team)+"/force").status(http.StatusOK)
	})

	t.Run("company restore and force delete take its addresses along", func(t *testing.T) {
		a.t = t
		geo := newGeo(a, "TR")
		r := a.post("/api/companies", map[string]any{"name": "Trash Co", "registered_address": geo.payload()}).status(http.StatusCreated)
		company := r.id()
		address := dig(t, r.obj(), "registered_address.id").(int)

		a.delete(a.path("/api/companies", company)).status(http.StatusOK)
		a.get(a.path("/api/addresses", address)).status(http.StatusNotFound)
		a.post(a.path("/api/companies", company)+"/restore", nil).status(http.StatusOK).
			expect("registered_address.id", address)
		a.get(a.path("/api/addresses", address)).status(http.StatusOK)

		a.delete(a.path("/api/companies", company)).status(http.StatusOK)
		a.delete(a.path("/api/companies", company)+"/force").status(http.StatusOK)
		var n int
		if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM addresses WHERE id = $1`, address).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatal("company address should be gone after force delete")
		}
	})

	t.Run("every resource has restore and force routes", func(t *testing.T) {
		a.t = t
		for _, p := range []string{
			"/api/users", "/api/teams", "/api/levels", "/api/countries", "/api/states", "/api/districts",
			"/api/talukas", "/api/address-types", "/api/contact-types", "/api/verification-statuses",
			"/api/addresses", "/api/companies", "/api/lots", "/api/contacts", "/api/employees",
			"/api/identity-verifications", "/api/education-verifications", "/api/address-verifications",
			"/api/pcc-verifications", "/api/employment-verifications", "/api/reference-verifications",
			"/api/icr-verifications", "/api/document-verifications",
		} {
			a.post(p+"/999999/restore", nil).status(http.StatusNotFound)
			a.delete(p + "/999999/force").status(http.StatusNotFound)
			a.get(fmt.Sprintf("%s?trashed=only", p)).status(http.StatusOK)
		}
	})
}
