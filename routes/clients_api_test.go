package routes

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

// Client portal logins: CRUD errors the form shows, stats, and one lot's access.
func TestClientsAPI(t *testing.T) {
	a := newAPI(t)
	company, other := newCompany(a, "Zenith"), newCompany(a, "Globex")
	lot := func(name string, companyID int) int {
		return a.createID("/api/lots", map[string]any{"name": name, "company_id": companyID})
	}
	lotA, lotB, lotC, foreign := lot("A", company), lot("B", company), lot("C", company), lot("X", other)
	body := func(name string, companyID int, lots ...int) map[string]any {
		return map[string]any{"first_name": name, "last_name": "Menon", "email": name + "@zenith.in", "mobile": "9876543210",
			"password": "Secret@123", "company_id": companyID, "lot_ids": append([]int{}, lots...)}
	}
	priya := a.createID("/api/clients", body("priya", company, lotA, lotB))
	rahul := a.createID("/api/clients", body("rahul", company, lotA))
	idleBody := body("idle", company, lotB)
	idleBody["is_active"] = false
	idle := a.createID("/api/clients", idleBody)
	gone := a.createID("/api/clients", body("gone", company, lotA))
	outsider := a.createID("/api/clients", body("outsider", other, foreign))
	a.delete(a.path("/api/clients", gone)).status(http.StatusOK)
	if _, err := testPool.Exec(context.Background(), `UPDATE clients SET last_login_at = NOW() WHERE id = $1`, priya); err != nil {
		t.Fatal(err)
	}

	lotIDs := func(client int) string {
		ids := []int{}
		for _, l := range a.get(a.path("/api/clients", client)).status(http.StatusOK).obj()["lots"].([]any) {
			ids = append(ids, int(l.(map[string]any)["id"].(float64)))
		}
		return fmt.Sprint(ids)
	}
	wantLots := func(client int, want ...int) {
		a.t.Helper()
		if got := lotIDs(client); got != fmt.Sprint(append([]int{}, want...)) {
			a.t.Fatalf("client %d lots = %s, want %v", client, got, want)
		}
	}
	errorText := func(r *result, field, want string) {
		a.t.Helper()
		r.status(http.StatusUnprocessableEntity).fieldError(field)
		if got := r.Body["errors"].(map[string]any)[field]; got != want {
			a.t.Fatalf("%s error = %q, want %q", field, got, want)
		}
	}

	t.Run("stats", func(t *testing.T) {
		a.t = t
		a.get(fmt.Sprintf("/api/clients/stats?company_id=%d", company)).status(http.StatusOK).
			expect("all", 3).expect("active", 2).expect("inactive", 1).expect("deleted", 1).expect("never_signed_in", 2)
		a.get(fmt.Sprintf("/api/clients/stats?lot_id=%d", lotA)).status(http.StatusOK).expect("all", 2).expect("deleted", 1)
		a.get("/api/clients/stats?search=priya").status(http.StatusOK).expect("all", 1).expect("never_signed_in", 0)
		a.get("/api/clients/stats").status(http.StatusOK).expect("all", 4)
		a.get("/api/clients/stats?lot_id=x").status(http.StatusUnprocessableEntity).fieldError("lot_id")
		// Every count matches the list the tab shows.
		for query, want := range map[string]int{"": 3, "&is_active=true": 2, "&is_active=false": 1, "&trashed=only": 1} {
			if n := a.get(fmt.Sprintf("/api/clients?company_id=%d%s", company, query)).status(http.StatusOK).total(); n != want {
				t.Fatalf("list %q total = %d, want %d", query, n, want)
			}
		}
	})

	t.Run("stats by lot", func(t *testing.T) {
		a.t = t
		rows := func(query string) string {
			a.t.Helper()
			out := ""
			for _, r := range a.get("/api/clients/stats/lots" + query).status(http.StatusOK).list() {
				out += fmt.Sprintf("%v:%v/%v ", r["lot_id"], r["clients"], r["active_clients"])
			}
			return out
		}
		want := fmt.Sprintf("%d:0/0 %d:2/1 %d:2/2 ", lotC, lotB, lotA)
		if got := rows(fmt.Sprintf("?company_id=%d", company)); got != want {
			t.Fatalf("rows = %q, want %q", got, want)
		}
		want = fmt.Sprintf("%d:0/0 %d:2/2 ", lotC, lotA)
		if got := rows(fmt.Sprintf("?company_id=%d&lot_ids=%d,%d,%d", company, lotA, lotC, foreign)); got != want {
			t.Fatalf("rows = %q, want %q", got, want)
		}
		a.get("/api/clients/stats/lots").status(http.StatusUnprocessableEntity).fieldError("company_id")
		a.get("/api/clients/stats/lots?company_id=1&lot_ids=1,x").status(http.StatusUnprocessableEntity).fieldError("lot_ids")
	})

	t.Run("create errors", func(t *testing.T) {
		a.t = t
		dup := body("priya", company, lotA, foreign)
		r := a.post("/api/clients", dup)
		errorText(r, "email", "email has already been taken")
		errorText(r, "lot_ids", fmt.Sprintf("lot %d does not belong to this company", foreign))
		errorText(a.post("/api/clients", body("new", company, 9999)), "lot_ids", "lot 9999 does not exist")
		errorText(a.post("/api/clients", body("new", 9999, lotA)), "company_id", "selected company_id does not exist")
		a.post("/api/clients", `{"first_name":5}`).status(http.StatusBadRequest)
	})

	t.Run("update", func(t *testing.T) {
		a.t = t
		p := a.path("/api/clients", rahul)
		errorText(a.put(p, map[string]any{"email": "priya@zenith.in"}), "email", "email has already been taken")
		a.put(p, map[string]any{"email": "rahul@zenith.in", "password": ""}).status(http.StatusOK)
		a.put(p, map[string]any{"first_name": "rahul"}).status(http.StatusOK).
			expect("mobile", "9876543210").expect("last_name", "Menon")
		r := a.put(p, map[string]any{"last_name": nil, "mobile": ""}).status(http.StatusOK)
		if r.obj()["last_name"] != nil || r.obj()["mobile"] != nil {
			t.Fatalf("not cleared: %v", r.obj())
		}
		wantLots(rahul, lotA)
		errorText(a.put(p, map[string]any{"company_id": other, "lot_ids": []int{lotA}}), "lot_ids",
			fmt.Sprintf("lot %d does not belong to this company", lotA))
		wantLots(rahul, lotA)
	})

	t.Run("restore", func(t *testing.T) {
		a.t = t
		p := a.path("/api/clients", gone)
		replacement := a.createID("/api/clients", body("gone", company))
		a.post(p+"/restore", nil).status(http.StatusConflict).fieldError("email")
		a.delete(a.path("/api/clients", replacement)).status(http.StatusOK)
		a.post(p+"/restore", nil).status(http.StatusOK)
		wantLots(gone, lotA)
		a.delete(p).status(http.StatusOK)
	})

	t.Run("lot access", func(t *testing.T) {
		a.t = t
		p := a.path("/api/lots", lotA) + "/clients"
		names := func(r *result) string {
			out := ""
			for _, c := range r.obj()["clients"].([]any) {
				out += c.(map[string]any)["name"].(string) + ","
			}
			return out
		}
		if got := names(a.get(p).status(http.StatusOK).expect("lot_id", lotA)); got != "priya Menon,rahul," {
			t.Fatalf("clients = %q", got)
		}

		// A bad id changes nothing.
		r := a.put(p, map[string]any{"client_ids": []int{idle, outsider, gone, 9999}})
		errorText(r, "client_ids.1", "client does not belong to this lot's company")
		errorText(r, "client_ids.2", "client does not exist")
		errorText(r, "client_ids.3", "client does not exist")
		wantLots(priya, lotA, lotB)
		wantLots(idle, lotB)

		r = a.put(p, map[string]any{"client_ids": []int{idle, priya, idle}}).status(http.StatusOK)
		if got := names(r); got != "idle Menon,priya Menon," {
			t.Fatalf("saved clients = %q", got)
		}
		wantLots(priya, lotA, lotB)
		wantLots(idle, lotA, lotB)
		wantLots(rahul)

		a.put(p, map[string]any{"client_ids": []int{}}).status(http.StatusOK)
		wantLots(priya, lotB)
		wantLots(idle, lotB)
		// A deleted client still comes back with the lots they had.
		a.post(a.path("/api/clients", gone)+"/restore", nil).status(http.StatusOK)
		wantLots(gone, lotA)

		a.put(p, map[string]any{}).status(http.StatusUnprocessableEntity).fieldError("client_ids")
		a.put(p, map[string]any{"client_ids": []int{0}}).status(http.StatusUnprocessableEntity).fieldError("client_ids.0")
		a.put("/api/lots/9999/clients", map[string]any{"client_ids": []int{}}).status(http.StatusNotFound)
		a.get("/api/lots/9999/clients").status(http.StatusNotFound)
		a.call(http.MethodPut, p, map[string]any{"client_ids": []int{}}, false).status(http.StatusUnauthorized)
	})
}
