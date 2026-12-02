package routes

import (
	"fmt"
	"net/http"
	"testing"
)

func TestUsersAPI(t *testing.T) {
	a := newAPI(t)
	team := newTeam(a, "Ops")
	team2 := newTeam(a, "Sales")
	level := a.createID("/api/levels", map[string]any{"name": "L1", "team_id": team})

	contractUser := map[string]any{
		"first_name": "test", "last_name": "test", "gender": "male", "date_of_birth": "30-08-1999",
		"email": "Test@User.com", "mobile": 1234567890, "password": "test@1234", "is_active": true,
		"team_id": team, "level_id": level,
	}
	var userID int

	t.Run("create with contract payload", func(t *testing.T) {
		a.t = t
		r := a.post("/api/users", contractUser).status(http.StatusCreated)
		r.expect("first_name", "test").expect("email", "test@user.com").expect("mobile", "1234567890").
			expect("gender", "male").expect("date_of_birth", "30-08-1999").expect("is_active", true).
			expect("team.name", "Ops").expect("level.name", "L1")
		if hasKey(r.obj(), "password") {
			t.Fatal("response leaks password")
		}
		userID = r.id()
	})

	t.Run("create minimal", func(t *testing.T) {
		a.t = t
		r := a.post("/api/users", map[string]any{"first_name": "Min", "email": "min@user.com", "password": "min@12345"}).status(http.StatusCreated)
		if r.obj()["team"] != nil || r.obj()["level"] != nil || r.obj()["last_name"] != nil {
			t.Fatalf("optional fields should be null: %v", r.obj())
		}
	})

	t.Run("create validation", func(t *testing.T) {
		a.t = t
		a.post("/api/users", map[string]any{"first_name": "dup", "email": "TEST@user.com", "password": "test@1234"}).
			status(http.StatusConflict).fieldError("email")
		a.post("/api/users", map[string]any{"email": "x@user.com", "password": "test@1234"}).status(http.StatusUnprocessableEntity).fieldError("first_name")
		a.post("/api/users", map[string]any{"first_name": "x", "password": "test@1234"}).status(http.StatusUnprocessableEntity).fieldError("email")
		a.post("/api/users", map[string]any{"first_name": "x", "email": "x@user.com"}).status(http.StatusUnprocessableEntity).fieldError("password")
		a.post("/api/users", map[string]any{"first_name": "x", "email": "x@user.com", "password": "test@1234", "team_id": 9999}).
			status(http.StatusUnprocessableEntity).fieldError("team_id")
		a.post("/api/users", map[string]any{"first_name": "x", "email": "x@user.com", "password": "test@1234", "gender": "unknown"}).
			status(http.StatusUnprocessableEntity).fieldError("gender")
	})

	t.Run("list and filter", func(t *testing.T) {
		a.t = t
		if got := a.get("/api/users").status(http.StatusOK).total(); got != 3 { // admin + 2
			t.Fatalf("total = %d, want 3", got)
		}
		r := a.get(fmt.Sprintf("/api/users?team_id=%d&level_id=%d", team, level)).status(http.StatusOK)
		if r.total() != 1 || r.list()[0]["email"] != "test@user.com" {
			t.Fatalf("team/level filter: %v", r.list())
		}
		if got := a.get("/api/users?search=min@user").status(http.StatusOK).total(); got != 1 {
			t.Fatalf("search total = %d, want 1", got)
		}
	})

	t.Run("show", func(t *testing.T) {
		a.t = t
		a.get(a.path("/api/users", userID)).status(http.StatusOK).expect("team.id", team)
		a.get("/api/users/9999").status(http.StatusNotFound)
	})

	t.Run("update", func(t *testing.T) {
		a.t = t
		a.patch(a.path("/api/users", userID), map[string]any{"first_name": "Renamed", "team_id": team2}).status(http.StatusOK).
			expect("first_name", "Renamed").expect("team.name", "Sales").expect("email", "test@user.com")
		a.patch(a.path("/api/users", userID), map[string]any{"email": "min@user.com"}).status(http.StatusConflict).fieldError("email")
		a.put("/api/users/9999", map[string]any{"first_name": "x"}).status(http.StatusNotFound)
	})

	t.Run("change password and deactivate", func(t *testing.T) {
		a.t = t
		a.patch(a.path("/api/users", userID), map[string]any{"password": "changed@123"}).status(http.StatusOK)
		a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": "test@user.com", "password": "changed@123"}, false).status(http.StatusOK)
		a.patch(a.path("/api/users", userID), map[string]any{"is_active": false}).status(http.StatusOK).expect("is_active", false)
		a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": "test@user.com", "password": "changed@123"}, false).status(http.StatusForbidden)
	})

	t.Run("cannot delete or deactivate self", func(t *testing.T) {
		a.t = t
		a.delete(a.path("/api/users", a.adminID)).status(http.StatusUnprocessableEntity)
		a.patch(a.path("/api/users", a.adminID), map[string]any{"is_active": false}).status(http.StatusUnprocessableEntity).fieldError("is_active")
	})

	t.Run("delete", func(t *testing.T) {
		a.t = t
		a.delete(a.path("/api/users", userID)).status(http.StatusOK)
		a.get(a.path("/api/users", userID)).status(http.StatusNotFound)
		// with its only user gone, the level can now be deleted
		a.delete(a.path("/api/levels", level)).status(http.StatusOK)
	})
}
