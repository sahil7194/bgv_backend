package routes

import (
	"context"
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
