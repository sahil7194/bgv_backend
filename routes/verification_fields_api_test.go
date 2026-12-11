package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The type-specific columns: saved with the record, returned by show and list,
// relations resolved to {id, name}, files by upload path, PCC password encrypted.
func TestVerificationFieldsAPI(t *testing.T) {
	a := newAPI(t)
	company := newCompany(a, "Acme")
	employee := a.createID("/api/employees", map[string]any{
		"first_name": "Asha", "email": "asha@user.com", "password": "asha@1234", "company_id": company,
	})
	status := a.createID("/api/verification-statuses", map[string]any{"title": "Pending"})
	district := newDistrict(a, "Pune")
	state := int(a.get(a.path("/api/districts", district)).obj()["state"].(map[string]any)["id"].(float64))

	t.Run("address round trip", func(t *testing.T) {
		a.t = t
		p := "/api/address-verifications"
		id := a.post(p, map[string]any{
			"verification_status_id": status, "employee_id": employee,
			"qa_required": true, "qa_status": "Approved", "area_type": "Urban", "current_address": "1 Test Road",
			"state_id": state, "district_id": district, "vendor_price": 1250.5, "sent_on": "2026-12-01T00:00:00",
			"ignored_column": "x",
		}).status(http.StatusCreated).
			expect("qa_required", true).expect("qa_status", "Approved").expect("current_address", "1 Test Road").
			expect("state.id", state).expect("district.name", "Pune").expect("district_id", district).
			expect("vendor_price", 1250.5).expect("sent_on", "2026-12-01T00:00:00").expect("attachments", "[]").
			expect("landmark", nil).id()

		// Omitted keys keep their value; null clears; booleans and lists fall back to their defaults.
		a.put(a.path(p, id), map[string]any{"landmark": "Near the park", "qa_status": nil, "qa_required": nil}).
			status(http.StatusOK).expect("landmark", "Near the park").expect("qa_status", nil).
			expect("qa_required", false).expect("current_address", "1 Test Road")

		item := a.get(fmt.Sprintf("%s?employee_id=%d", p, employee)).status(http.StatusOK).list()[0]
		if item["landmark"] != "Near the park" || item["area_type"] != "Urban" {
			t.Fatalf("list item is missing fields: %v", item)
		}
	})

	t.Run("dates and years", func(t *testing.T) {
		a.t = t
		p := "/api/education-verifications"
		a.post(p, map[string]any{
			"verification_status_id": status, "employee_id": employee,
			"college_name": "Test College", "passing_year": 2019, "completed_at": "2026-12-05T10:30:00",
		}).status(http.StatusCreated).expect("passing_year", 2019).expect("completed_at", "2026-12-05T10:30:00")
		a.post("/api/identity-verifications", map[string]any{
			"verification_status_id": status, "employee_id": employee, "dob": "30-08-1999",
		}).status(http.StatusCreated).expect("dob", "30-08-1999")
	})

	t.Run("validation", func(t *testing.T) {
		a.t = t
		base := map[string]any{"verification_status_id": status, "employee_id": employee}
		with := func(k string, v any) map[string]any {
			m := map[string]any{k: v}
			for bk, bv := range base {
				m[bk] = bv
			}
			return m
		}
		a.post("/api/identity-verifications", with("dob", "1999-08-30")).status(http.StatusUnprocessableEntity).fieldError("dob")
		a.post("/api/identity-verifications", with("doc_number", strings.Repeat("9", 101))).status(http.StatusUnprocessableEntity).fieldError("doc_number")
		a.post("/api/identity-verifications", with("state_id", 999999)).status(http.StatusUnprocessableEntity).fieldError("state_id")
		a.post("/api/identity-verifications", with("front_file", "../../etc/passwd")).status(http.StatusUnprocessableEntity).fieldError("front_file")
		a.post("/api/address-verifications", with("attachments", []string{"http://x"})).status(http.StatusUnprocessableEntity).fieldError("attachments")
		a.post("/api/address-verifications", with("vendor_price", -1)).status(http.StatusUnprocessableEntity).fieldError("vendor_price")
		a.post("/api/education-verifications", with("passing_year", 19)).status(http.StatusUnprocessableEntity).fieldError("passing_year")
		a.post("/api/address-verifications", with("qa_required", "yes")).status(http.StatusUnprocessableEntity).fieldError("qa_required")
		// A bad type-specific field stops the whole save.
		if got := a.get("/api/identity-verifications?per_page=100").total(); got != 1 {
			t.Fatalf("identity records = %d, want 1", got)
		}
	})

	t.Run("pcc portal password is encrypted and kept out of lists", func(t *testing.T) {
		a.t = t
		p := "/api/pcc-verifications"
		id := a.post(p, map[string]any{
			"verification_status_id": status, "employee_id": employee, "portal_login_id": "asha", "portal_password": "portal@123",
		}).status(http.StatusCreated).expect("portal_password", "portal@123").id()

		var stored string
		if err := testPool.QueryRow(context.Background(), "SELECT portal_password FROM pcc_verifications WHERE id = $1", id).Scan(&stored); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(stored, "enc:v1:") || strings.Contains(stored, "portal@123") {
			t.Fatalf("password stored as %q", stored)
		}
		a.get(a.path(p, id)).status(http.StatusOK).expect("portal_password", "portal@123")
		item := a.get(p).status(http.StatusOK).list()[0]
		if _, ok := item["portal_password"]; ok {
			t.Fatalf("list returned portal_password: %v", item)
		}
		if item["portal_login_id"] != "asha" {
			t.Fatalf("list item = %v", item)
		}
	})

	t.Run("uploads", func(t *testing.T) {
		a.t = t
		png := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 64)...)
		res := upload(t, a, "Front side.png", png)
		if res.Code != http.StatusCreated {
			t.Fatalf("upload status = %d: %s", res.Code, res.Body.String())
		}
		var body struct {
			Data struct {
				Path        string `json:"path"`
				Name        string `json:"name"`
				ContentType string `json:"content_type"`
			} `json:"data"`
		}
		_ = json.Unmarshal(res.Body.Bytes(), &body)
		if !strings.HasPrefix(body.Data.Path, "uploads/") || !strings.HasSuffix(body.Data.Path, "-Front-side.png") || body.Data.ContentType != "image/png" {
			t.Fatalf("upload = %+v", body.Data)
		}

		// Served back to signed-in users only.
		get := func(withAuth bool) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodGet, "/api/"+body.Data.Path, nil)
			if withAuth {
				req.Header.Set("Authorization", "Bearer "+a.token)
			}
			rec := httptest.NewRecorder()
			a.h.ServeHTTP(rec, req)
			return rec
		}
		if rec := get(true); rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), png) {
			t.Fatalf("download status = %d, %d bytes", rec.Code, rec.Body.Len())
		}
		if rec := get(false); rec.Code != http.StatusUnauthorized {
			t.Fatalf("download without token = %d", rec.Code)
		}

		a.post("/api/document-verifications", map[string]any{
			"verification_status_id": status, "employee_id": employee,
			"front_file": body.Data.Path, "attachments": []string{body.Data.Path},
		}).status(http.StatusCreated).expect("front_file", body.Data.Path)

		if res := upload(t, a, "notes.txt", []byte("plain text")); res.Code != http.StatusUnprocessableEntity {
			t.Fatalf("text upload status = %d", res.Code)
		}
		if res := upload(t, a, "big.pdf", append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte("a"), 2<<20)...)); res.Code != http.StatusUnprocessableEntity {
			t.Fatalf("oversized upload status = %d", res.Code)
		}
	})
}

func upload(t *testing.T, a *api, name string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	fw.Write(content)
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/uploads", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+a.token)
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	return rec
}
