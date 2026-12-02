package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend_bgv/config"
	"backend_bgv/utils"
)

// These cases are all rejected before the database is touched, so a nil pool is fine.
func newTestServer() (http.Handler, *utils.JWTManager) {
	cfg := config.AppConfig{Name: "BGV", Env: "test", JWTSecret: "0123456789abcdef0123456789abcdef", JWTTTL: time.Hour, PasswordResetTTL: time.Hour}
	return Register(cfg, nil), utils.NewJWTManager(cfg.JWTSecret, cfg.Name, cfg.JWTTTL)
}

func do(h http.Handler, method, path, body, authz string) (*httptest.ResponseRecorder, utils.Response) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var resp utils.Response
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	return rec, resp
}

func TestAuthValidation(t *testing.T) {
	h, _ := newTestServer()

	cases := []struct {
		name, path, body string
		status           int
		errField         string
	}{
		{"login empty body", "/api/auth/login", "", 400, ""},
		{"login bad json", "/api/auth/login", "{", 400, ""},
		{"login missing password", "/api/auth/login", `{"email":"test@user.com"}`, 422, "password"},
		{"login bad email", "/api/auth/login", `{"email":"nope","password":"x"}`, 422, "email"},
		{"forgot missing email", "/api/auth/forgot-password", `{}`, 422, "email"},
		{"reset short password", "/api/auth/reset-password", `{"token":"t","password":"short","confirm_password":"short"}`, 422, "password"},
		{"reset mismatch", "/api/auth/reset-password", `{"token":"t","password":"test@123","confirm_password":"test@124"}`, 422, "confirm_password"},
		{"reset missing token", "/api/auth/reset-password", `{"password":"test@123","confirm_password":"test@123"}`, 422, "token"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec, resp := do(h, http.MethodPost, tc.path, tc.body, "")
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tc.status, rec.Body.String())
			}
			if resp.Success {
				t.Fatal("expected success=false")
			}
			if tc.errField != "" && resp.Errors[tc.errField] == "" {
				t.Fatalf("expected error on %q, got %v", tc.errField, resp.Errors)
			}
		})
	}
}

func TestMeRequiresValidToken(t *testing.T) {
	h, _ := newTestServer()
	other := utils.NewJWTManager("ffffffffffffffffffffffffffffffff", "BGV", time.Hour)
	badTok, _ := other.Generate(1, "a@b.com")

	for name, authz := range map[string]string{
		"no header":     "",
		"wrong scheme":  "Basic abc",
		"garbage token": "Bearer not.a.jwt",
		"wrong secret":  "Bearer " + badTok,
	} {
		t.Run(name, func(t *testing.T) {
			rec, _ := do(h, http.MethodGet, "/api/auth/me", "", authz)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}
		})
	}
}

func TestMethodAndNotFound(t *testing.T) {
	h, _ := newTestServer()
	if rec, _ := do(h, http.MethodGet, "/api/auth/login", "", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET login status = %d, want 405", rec.Code)
	}
	if rec, _ := do(h, http.MethodGet, "/api/nope", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown route status = %d, want 404", rec.Code)
	}
}
