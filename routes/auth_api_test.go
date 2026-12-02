package routes

import (
	"context"
	"net/http"
	"testing"

	"backend_bgv/utils"
)

func TestAuthAPI(t *testing.T) {
	a := newAPI(t)
	ctx := context.Background()

	t.Run("login", func(t *testing.T) {
		a.t = t
		r := a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": "  ADMIN@test.local ", "password": adminPassword}, false).status(http.StatusOK)
		r.expect("token_type", "Bearer").expect("user.email", adminEmail)
		if r.obj()["access_token"] == "" || r.obj()["expires_in"].(float64) <= 0 {
			t.Fatalf("bad token payload: %v", r.obj())
		}
		if hasKey(r.obj()["user"].(map[string]any), "password") {
			t.Fatal("login response leaks password")
		}
		a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": adminEmail, "password": "wrong-pass"}, false).status(http.StatusUnauthorized)
		a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": "nobody@test.local", "password": "whatever1"}, false).status(http.StatusUnauthorized)
	})

	t.Run("inactive user cannot log in", func(t *testing.T) {
		a.t = t
		a.post("/api/users", map[string]any{"first_name": "Off", "email": "off@test.local", "password": "off@12345", "is_active": false}).status(http.StatusCreated)
		a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": "off@test.local", "password": "off@12345"}, false).status(http.StatusForbidden)
	})

	t.Run("me", func(t *testing.T) {
		a.t = t
		a.get("/api/auth/me").status(http.StatusOK).expect("id", a.adminID).expect("email", adminEmail)
		a.call(http.MethodGet, "/api/auth/me", nil, false).status(http.StatusUnauthorized)
	})

	t.Run("forgot password", func(t *testing.T) {
		a.t = t
		// same response whether or not the email exists
		a.call(http.MethodPost, "/api/auth/forgot-password", map[string]any{"email": adminEmail}, false).status(http.StatusOK)
		a.call(http.MethodPost, "/api/auth/forgot-password", map[string]any{"email": "nobody@test.local"}, false).status(http.StatusOK)

		var n int
		if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM password_resets WHERE email = $1 AND used_at IS NULL`, adminEmail).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("active reset tokens for admin = %d, want 1", n)
		}
		a.call(http.MethodPost, "/api/auth/forgot-password", map[string]any{"email": "bad"}, false).status(http.StatusUnprocessableEntity).fieldError("email")
	})

	t.Run("reset password", func(t *testing.T) {
		a.t = t
		const token = "known-reset-token"
		if _, err := testPool.Exec(ctx,
			`INSERT INTO password_resets (email, token, expires_at) VALUES ($1, $2, NOW() + INTERVAL '1 hour')`,
			adminEmail, utils.SHA256(token)); err != nil {
			t.Fatal(err)
		}
		body := map[string]any{"token": token, "password": "brand@new1", "confirm_password": "brand@new1"}
		a.call(http.MethodPost, "/api/auth/reset-password", body, false).status(http.StatusOK)
		// token is single-use
		a.call(http.MethodPost, "/api/auth/reset-password", body, false).status(http.StatusBadRequest)

		a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": adminEmail, "password": "brand@new1"}, false).status(http.StatusOK)
		a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": adminEmail, "password": adminPassword}, false).status(http.StatusUnauthorized)
	})

	t.Run("expired reset token", func(t *testing.T) {
		a.t = t
		const token = "expired-reset-token"
		if _, err := testPool.Exec(ctx,
			`INSERT INTO password_resets (email, token, expires_at) VALUES ($1, $2, NOW() - INTERVAL '1 minute')`,
			adminEmail, utils.SHA256(token)); err != nil {
			t.Fatal(err)
		}
		a.call(http.MethodPost, "/api/auth/reset-password",
			map[string]any{"token": token, "password": "brand@new2", "confirm_password": "brand@new2"}, false).status(http.StatusBadRequest)
	})
}
