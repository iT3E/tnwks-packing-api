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
	r.Header.Set("X-Auth-Request-Email", "planner@tnwks.us")
	if got := userEmail(r); got != "planner@tnwks.us" {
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

// TestSeedNonEmpty guards against an accidentally emptied seed list shipping.
func TestSeedNonEmpty(t *testing.T) {
	total := 0
	for _, c := range seedCategories {
		if c.Category == "" {
			t.Errorf("category with empty name")
		}
		total += len(c.Items)
	}
	if total < 50 {
		t.Fatalf("expected the full packing list (>=50 items), got %d", total)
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
	s := &server{}
	rec := httptest.NewRecorder()
	s.handleItemByID(rec, httptest.NewRequest(http.MethodPatch, "/items/not-a-number", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-numeric id, got %d", rec.Code)
	}
}

func TestReorderMethodNotAllowed(t *testing.T) {
	s := &server{}
	rec := httptest.NewRecorder()
	s.handleReorder(rec, httptest.NewRequest(http.MethodGet, "/items/reorder", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET /items/reorder, got %d", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "POST") {
		t.Fatalf("Allow header should list POST, got %q", allow)
	}
}

func TestItemsMethodNotAllowed(t *testing.T) {
	s := &server{}
	rec := httptest.NewRecorder()
	s.handleItems(rec, httptest.NewRequest(http.MethodPut, "/items", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "GET") {
		t.Fatalf("Allow header should list GET, got %q", allow)
	}
}
