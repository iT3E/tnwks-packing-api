package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestURLString(t *testing.T) {
	got := url{user: "app", pass: "p@ss word", host: "db", port: "5432", db: "vantrip"}.String()
	want := "host=db port=5432 user=app password=p@ss word dbname=vantrip sslmode=prefer"
	if got != want {
		t.Fatalf("dsn mismatch\n got: %q\nwant: %q", got, want)
	}
}

func TestURLStringNoPassword(t *testing.T) {
	got := url{user: "app", host: "db", port: "5432", db: "vantrip"}.String()
	if strings.Contains(got, "password=") {
		t.Fatalf("password key should be absent when empty: %q", got)
	}
}

func TestUserEmail(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/items", nil)
	r.Header.Set("X-Auth-Request-Email", "planner@example.com")
	if got := userEmail(r); got != "planner@example.com" {
		t.Fatalf("userEmail = %q", got)
	}
}

func TestEnvOr(t *testing.T) {
	t.Setenv("PACKING_TEST_KEY", "")
	if got := envOr("PACKING_TEST_KEY", "fallback"); got != "fallback" {
		t.Fatalf("empty env should fall back, got %q", got)
	}
	t.Setenv("PACKING_TEST_KEY", "set")
	if got := envOr("PACKING_TEST_KEY", "fallback"); got != "set" {
		t.Fatalf("set env should win, got %q", got)
	}
}

// seedTotal counts items across a seed list.
func seedTotal(seed []seedCategory) int {
	n := 0
	for _, c := range seed {
		n += len(c.Items)
	}
	return n
}

// TestPackingSeedNonEmpty guards against an accidentally emptied seed list shipping.
func TestPackingSeedNonEmpty(t *testing.T) {
	for _, c := range packingSeed {
		if c.Category == "" {
			t.Errorf("category with empty name")
		}
	}
	if total := seedTotal(packingSeed); total < 10 {
		t.Fatalf("expected the example packing list (>=10 items), got %d", total)
	}
}

// TestTodoSeedNonEmpty guards the to-do seed and checks that its "Done"
// section is seeded pre-checked.
func TestTodoSeedNonEmpty(t *testing.T) {
	for _, c := range todoSeed {
		if c.Category == "" {
			t.Errorf("category with empty name")
		}
	}
	if total := seedTotal(todoSeed); total < 5 {
		t.Fatalf("expected the example to-do list (>=5 items), got %d", total)
	}
	checked := 0
	for _, c := range todoSeed {
		for _, it := range c.Items {
			if it.Done {
				checked++
			}
		}
	}
	if checked == 0 {
		t.Fatalf("expected some pre-checked (Done) to-do items, got none")
	}
}

func TestHealthz(t *testing.T) {
	s := &server{}
	rec := httptest.NewRecorder()
	s.handleHealthz(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz status = %d", rec.Code)
	}
}

func TestItemByIDInvalid(t *testing.T) {
	rs := &resource{path: "/items"}
	rec := httptest.NewRecorder()
	rs.handleItemByID(rec, httptest.NewRequest(http.MethodPatch, "/items/not-a-number", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-numeric id, got %d", rec.Code)
	}
}

func TestReorderMethodNotAllowed(t *testing.T) {
	rs := &resource{path: "/items"}
	rec := httptest.NewRecorder()
	rs.handleReorder(rec, httptest.NewRequest(http.MethodGet, "/items/reorder", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET /items/reorder, got %d", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "POST") {
		t.Fatalf("Allow header should list POST, got %q", allow)
	}
}

func TestItemsMethodNotAllowed(t *testing.T) {
	rs := &resource{path: "/items"}
	rec := httptest.NewRecorder()
	rs.handleItems(rec, httptest.NewRequest(http.MethodPut, "/items", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "GET") {
		t.Fatalf("Allow header should list GET, got %q", allow)
	}
}

func TestCatTable(t *testing.T) {
	rs := &resource{table: "todo_items"}
	if got := rs.catTable(); got != "todo_items_categories" {
		t.Fatalf("catTable = %q", got)
	}
}

func TestCategoryByIDInvalid(t *testing.T) {
	rs := &resource{path: "/todos"}
	rec := httptest.NewRecorder()
	rs.handleCategoryByID(rec, httptest.NewRequest(http.MethodPatch, "/todos/categories/not-a-number", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-numeric category id, got %d", rec.Code)
	}
}

func TestCategoriesMethodNotAllowed(t *testing.T) {
	rs := &resource{path: "/todos"}
	rec := httptest.NewRecorder()
	rs.handleCategories(rec, httptest.NewRequest(http.MethodGet, "/todos/categories", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET /todos/categories, got %d", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "POST") {
		t.Fatalf("Allow header should list POST, got %q", allow)
	}
}

func TestCategoryReorderMethodNotAllowed(t *testing.T) {
	rs := &resource{path: "/todos"}
	rec := httptest.NewRecorder()
	rs.handleCategoryReorder(rec, httptest.NewRequest(http.MethodGet, "/todos/categories/reorder", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET /todos/categories/reorder, got %d", rec.Code)
	}
}
