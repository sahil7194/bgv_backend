package routes

import (
	"context"
	"net/http"
	"testing"
)

func TestVerificationStatusesAPI(t *testing.T) {
	a := newAPI(t)
	const p = "/api/verification-statuses"
	// Start from no statuses (newAPI seeds "Created"), so counts and ids below are exact.
	if _, err := testPool.Exec(context.Background(), "TRUNCATE verification_statuses RESTART IDENTITY CASCADE"); err != nil {
		t.Fatal(err)
	}

	t.Run("create with contract payload", func(t *testing.T) {
		a.t = t
		a.post(p, map[string]any{
			"title": "test title", "description": "test description", "type": "test type",
			"show_on_report": "test verification title", "is_active": true,
		}).status(http.StatusCreated).
			expect("title", "test title").expect("description", "test description").expect("type", "test type").
			expect("show_on_report", "test verification title").expect("is_active", true)
		r := a.post(p, map[string]any{"title": "Only title", "is_active": false}).status(http.StatusCreated)
		if r.obj()["description"] != nil || r.obj()["type"] != nil {
			t.Fatalf("optional fields should be null: %v", r.obj())
		}
	})

	t.Run("create validation", func(t *testing.T) {
		a.t = t
		a.post(p, map[string]any{"type": "x"}).status(http.StatusUnprocessableEntity).fieldError("title")
		a.post(p, map[string]any{"title": "x", "type": longString(101)}).status(http.StatusUnprocessableEntity).fieldError("type")
	})

	t.Run("list and filter", func(t *testing.T) {
		a.t = t
		if got := a.get(p).status(http.StatusOK).total(); got != 2 {
			t.Fatalf("total = %d, want 2", got)
		}
		if got := a.get(p + "?type=test%20type").status(http.StatusOK).total(); got != 1 {
			t.Fatalf("type filter total = %d, want 1", got)
		}
		if got := a.get(p + "?is_active=false").status(http.StatusOK).total(); got != 1 {
			t.Fatalf("inactive total = %d, want 1", got)
		}
		if got := a.get(p + "?search=only").status(http.StatusOK).total(); got != 1 {
			t.Fatalf("search total = %d, want 1", got)
		}
	})

	t.Run("show, update, delete", func(t *testing.T) {
		a.t = t
		a.get(p+"/1").status(http.StatusOK).expect("title", "test title")
		a.patch(p+"/1", map[string]any{"title": "Clear", "is_active": false}).status(http.StatusOK).
			expect("title", "Clear").expect("type", "test type").expect("is_active", false)
		a.get(p + "/9999").status(http.StatusNotFound)
		a.delete(p + "/1").status(http.StatusOK)
		a.delete(p + "/1").status(http.StatusNotFound)
	})
}
