package routes

// Database-backed API tests.
//
// They run only when TEST_DB_URL points at a disposable Postgres database whose
// name contains "test" (every table is truncated between tests), e.g.:
//
//	TEST_DB_URL="postgres://postgres:test@localhost:55432/bgv_test?sslmode=disable" make test
//
// Without TEST_DB_URL these tests are skipped.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend_bgv/config"
	"backend_bgv/utils"
)

const (
	adminEmail    = "admin@test.local"
	adminPassword = "admin@1234"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL != "" {
		if err := setupTestDB(dbURL); err != nil {
			fmt.Fprintln(os.Stderr, "integration test setup:", err)
			os.Exit(1)
		}
	}
	code := m.Run()
	if testPool != nil {
		testPool.Close()
	}
	os.Exit(code)
}

func setupTestDB(dbURL string) error {
	u, err := url.Parse(dbURL)
	if err != nil {
		return err
	}
	if !strings.Contains(strings.TrimPrefix(u.Path, "/"), "test") {
		return errors.New(`refusing to run: TEST_DB_URL database name must contain "test" (all tables are truncated)`)
	}

	m, err := migrate.New("file://../db/migrations", dbURL)
	if err != nil {
		return err
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	if srcErr, dbErr := m.Close(); srcErr != nil || dbErr != nil {
		return errors.Join(srcErr, dbErr)
	}

	testPool, err = pgxpool.New(context.Background(), dbURL)
	if err != nil {
		return err
	}
	return testPool.Ping(context.Background())
}

// api is a test client bound to a fresh database and a logged-in admin.
type api struct {
	t       *testing.T
	h       http.Handler
	token   string
	adminID int
}

// newAPI truncates every table, seeds an admin user and the initial employee
// status ("Created", as db/seeder does) and logs in through the API.
func newAPI(t *testing.T) *api {
	t.Helper()
	if testPool == nil {
		t.Skip("TEST_DB_URL not set; skipping database-backed API test")
	}
	ctx := context.Background()
	if _, err := testPool.Exec(ctx, `
		TRUNCATE identity_verifications, education_verifications, address_verifications,
		         pcc_verifications, employment_verifications, reference_verifications,
		         icr_verifications, document_verifications,
		         verification_statuses, employees, contacts, contact_types, lots, companies,
		         addresses, address_types, talukas, districts, states, countries,
		         password_resets, users, levels, teams
		RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal("truncate:", err)
	}
	hash, err := utils.HashPassword(adminPassword)
	if err != nil {
		t.Fatal(err)
	}
	var adminID int
	if err := testPool.QueryRow(ctx,
		`INSERT INTO users (first_name, email, password) VALUES ('Admin', $1, $2) RETURNING id`,
		adminEmail, hash).Scan(&adminID); err != nil {
		t.Fatal("seed admin:", err)
	}
	if _, err := testPool.Exec(ctx,
		`INSERT INTO verification_statuses (title, type, status_type) VALUES ('Created', 'pending', 'employee')`); err != nil {
		t.Fatal("seed Created status:", err)
	}

	cfg := config.AppConfig{
		Name: "BGV", Env: "test", JWTSecret: "0123456789abcdef0123456789abcdef",
		JWTTTL: time.Hour, PasswordResetTTL: time.Hour,
		DataEncryptionKey: "test-data-key-0123456789abcdef0123", UploadDir: t.TempDir(), UploadMaxMB: 1,
	}
	a := &api{t: t, h: Register(cfg, testPool), adminID: adminID}
	res := a.call(http.MethodPost, "/api/auth/login", map[string]any{"email": adminEmail, "password": adminPassword}, false)
	res.status(http.StatusOK)
	a.token = res.obj()["access_token"].(string)
	return a
}

// result is a decoded response with assertion helpers.
type result struct {
	t      *testing.T
	label  string
	Code   int
	Body   map[string]any
	rawRes string
}

func (a *api) call(method, path string, body any, withAuth bool) *result {
	a.t.Helper()
	var rd *bytes.Reader
	switch b := body.(type) {
	case nil:
		rd = bytes.NewReader(nil)
	case string:
		rd = bytes.NewReader([]byte(b))
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			a.t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("Content-Type", "application/json")
	if withAuth {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)

	res := &result{t: a.t, label: method + " " + path, Code: rec.Code, rawRes: rec.Body.String()}
	if err := json.Unmarshal(rec.Body.Bytes(), &res.Body); err != nil {
		a.t.Fatalf("%s: response is not JSON: %q", res.label, rec.Body.String())
	}
	return res
}

func (a *api) get(path string) *result { a.t.Helper(); return a.call(http.MethodGet, path, nil, true) }
func (a *api) post(path string, body any) *result {
	a.t.Helper()
	return a.call(http.MethodPost, path, body, true)
}
func (a *api) put(path string, body any) *result {
	a.t.Helper()
	return a.call(http.MethodPut, path, body, true)
}
func (a *api) patch(path string, body any) *result {
	a.t.Helper()
	return a.call(http.MethodPatch, path, body, true)
}
func (a *api) delete(path string) *result {
	a.t.Helper()
	return a.call(http.MethodDelete, path, nil, true)
}
func (a *api) createID(path string, body any) int {
	a.t.Helper()
	return a.post(path, body).status(201).id()
}
func (a *api) path(prefix string, id int) string { return fmt.Sprintf("%s/%d", prefix, id) }

// status asserts the HTTP status (and the success flag that goes with it).
func (r *result) status(want int) *result {
	r.t.Helper()
	if r.Code != want {
		r.t.Fatalf("%s: status = %d, want %d\n%s", r.label, r.Code, want, r.rawRes)
	}
	if success, _ := r.Body["success"].(bool); success != (want < 400) {
		r.t.Fatalf("%s: success = %v for status %d", r.label, success, want)
	}
	return r
}

// fieldError asserts a validation error was reported for field.
func (r *result) fieldError(field string) *result {
	r.t.Helper()
	errs, _ := r.Body["errors"].(map[string]any)
	if _, ok := errs[field]; !ok {
		r.t.Fatalf("%s: expected error on %q, got %v", r.label, field, errs)
	}
	return r
}

func (r *result) obj() map[string]any {
	r.t.Helper()
	d, ok := r.Body["data"].(map[string]any)
	if !ok {
		r.t.Fatalf("%s: data is not an object: %s", r.label, r.rawRes)
	}
	return d
}

func (r *result) list() []map[string]any {
	r.t.Helper()
	items, ok := r.Body["data"].([]any)
	if !ok {
		r.t.Fatalf("%s: data is not a list: %s", r.label, r.rawRes)
	}
	out := make([]map[string]any, len(items))
	for i, it := range items {
		out[i] = it.(map[string]any)
	}
	return out
}

func (r *result) total() int {
	r.t.Helper()
	meta, ok := r.Body["meta"].(map[string]any)
	if !ok {
		r.t.Fatalf("%s: missing pagination meta: %s", r.label, r.rawRes)
	}
	return int(meta["total"].(float64))
}

func (r *result) id() int {
	r.t.Helper()
	return int(r.obj()["id"].(float64))
}

// expect asserts data[key] (dotted paths walk nested objects) equals want.
func (r *result) expect(key string, want any) *result {
	r.t.Helper()
	got := dig(r.t, r.obj(), key)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		r.t.Fatalf("%s: data.%s = %v, want %v", r.label, key, got, want)
	}
	return r
}

func dig(t *testing.T, m map[string]any, key string) any {
	t.Helper()
	var cur any = m
	for _, part := range strings.Split(key, ".") {
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = obj[part]
	}
	if f, ok := cur.(float64); ok && f == float64(int(f)) {
		return int(f)
	}
	return cur
}

func hasKey(m map[string]any, key string) bool {
	_, ok := m[key]
	return ok
}
