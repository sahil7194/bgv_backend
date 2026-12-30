package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSPerPrefix(t *testing.T) {
	const (
		console = "https://console.example"
		form    = "https://form.example"
		portal  = "https://portal.example"
	)
	h := CORS([]string{console}, []CORSRule{
		{Prefix: "/api/public/invites/", Origins: []string{form}},
		{Prefix: "/api/client/", Origins: []string{portal + "/"}},
	}, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))

	cases := []struct {
		origin, path string
		allowed      bool
	}{
		{console, "/api/employees", true},
		{console, "/api/clients", true}, // staff client management, not the portal
		{console, "/api/client/employees", false},
		{console, "/api/public/invites/abc", false},
		{form, "/api/public/invites/abc/steps", true},
		{form, "/api/employees", false},
		{form, "/api/client/employees", false},
		{portal, "/api/client/employees", true},
		{portal, "/api/client/auth/login", true},
		{portal, "/api/employees", false},
		{portal, "/api/clients", false},
		{portal, "/api/public/invites/abc", false},
		{"http://localhost:4200", "/api/employees", false}, // not local env
	}
	for _, c := range cases {
		for _, preflight := range []bool{false, true} {
			method := http.MethodGet
			if preflight {
				method = http.MethodOptions
			}
			req := httptest.NewRequest(method, c.path, nil)
			req.Header.Set("Origin", c.origin)
			if preflight {
				req.Header.Set("Access-Control-Request-Method", "GET")
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			got := rec.Header().Get("Access-Control-Allow-Origin") == c.origin
			if got != c.allowed {
				t.Errorf("%s %s from %s (preflight=%v): allowed=%v, want %v", method, c.path, c.origin, preflight, got, c.allowed)
			}
			if preflight && c.allowed && rec.Code != http.StatusNoContent {
				t.Errorf("preflight %s from %s: status %d, want 204", c.path, c.origin, rec.Code)
			}
		}
	}
}

func TestCORSLocalhostInLocalEnv(t *testing.T) {
	h := CORS(nil, []CORSRule{{Prefix: "/api/client/", Origins: nil}}, true)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	for _, path := range []string{"/api/employees", "/api/client/lots", "/api/public/invites/x"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Origin", "http://localhost:4300")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:4300" {
			t.Errorf("%s: localhost not allowed in local env", path)
		}
	}
}

func TestCORSMultipleOriginsPerApp(t *testing.T) {
	h := CORS([]string{"https://crm.acme.com", "https://crm-acme.vercel.app"}, []CORSRule{
		{Prefix: "/api/client/", Origins: []string{"https://portal.acme.com", "https://portal-acme.vercel.app"}},
		{Prefix: "/api/public/invites/", Origins: []string{"https://form.acme.com", "https://form-acme.vercel.app"}},
	}, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))

	cases := []struct {
		origin, path string
		allowed      bool
	}{
		{"https://crm.acme.com", "/api/employees", true},
		{"https://crm-acme.vercel.app", "/api/employees", true},
		{"https://CRM-acme.vercel.app", "/api/lots", true},
		{"https://portal.acme.com", "/api/client/lots", true},
		{"https://portal-acme.vercel.app", "/api/client/lots", true},
		{"https://form.acme.com", "/api/public/invites/x", true},
		{"https://form-acme.vercel.app", "/api/public/invites/x/steps", true},
		{"https://portal-acme.vercel.app", "/api/employees", false},
		{"https://form-acme.vercel.app", "/api/client/lots", false},
		{"https://crm-acme.vercel.app", "/api/client/lots", false},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodOptions, c.path, nil)
		req.Header.Set("Origin", c.origin)
		req.Header.Set("Access-Control-Request-Method", "POST")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		got := rec.Header().Get("Access-Control-Allow-Origin") == c.origin
		if got != c.allowed || rec.Code != http.StatusNoContent {
			t.Errorf("preflight %s from %s: allowed=%v status=%d, want allowed=%v status=204", c.path, c.origin, got, rec.Code, c.allowed)
		}
	}
}
