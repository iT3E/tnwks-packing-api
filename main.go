// Command tnwks-packing-api is the tiny write-backend for the Van Trip site on
// the sites platform (sites.tnwks.us/van-trip-colorado-2026/).
//
// The frontend is an otherwise-static Angular SPA; two pieces of shared, mutable,
// multi-user state need a server + a real store: the packing list and the to-do
// (action items) list. Both are the same shape — an ordered, categorized,
// checkable list — so this service serves them as two instances of one
// {@link resource} over two Postgres tables, exposed under /items* and /todos*.
//
// Auth is NOT handled here. The service is only ever reached through the
// cluster ingress, which gates the path behind oauth2-proxy (the same Cognito
// session that gates the private budget.json). By the time a request lands here
// it is already authenticated; we read the X-Auth-Request-Email header that
// oauth2-proxy injects purely to stamp "who last touched this".
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Item is one list entry as sent to / received from the client. The same shape
// backs both the packing list and the to-do list.
type Item struct {
	ID        int64     `json:"id"`
	Category  string    `json:"category"`
	Label     string    `json:"label"`
	Checked   bool      `json:"checked"`
	Position  int       `json:"position"`
	UpdatedBy string    `json:"updatedBy,omitempty"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Category is one section. Sections used to be implicit — derived from the
// distinct `category` strings on the items — but an empty section (created or
// emptied) has no item to derive from, so sections are now first-class rows.
// Items are still keyed to a section by name (Item.Category == Category.Name),
// so renaming a section bulk-renames its items in the same transaction.
type Category struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Position  int       `json:"position"`
	UpdatedBy string    `json:"updatedBy,omitempty"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type server struct {
	pool *pgxpool.Pool
}

// resource is one ordered, categorized, checkable list backed by a single table.
// The packing list and the to-do list are two instances of it; everything below
// is table-agnostic so the two share all logic and differ only in `table`,
// `path`, and `seed`. `table` and `path` are internal constants (never user
// input), so interpolating `table` into SQL is safe.
type resource struct {
	pool  *pgxpool.Pool
	table string         // Postgres table, e.g. "packing_items"
	path  string         // route base, e.g. "/items"
	seed  []seedCategory // initial contents, loaded once on an empty table
}

func main() {
	ctx := context.Background()

	dsn := databaseURL()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	// Postgres may still be starting (or the pod raced the DB) — retry the
	// first ping rather than crash-looping the pod on a cold cluster.
	if err := waitForDB(ctx, pool); err != nil {
		log.Fatalf("postgres never became ready: %v", err)
	}

	s := &server{pool: pool}

	// The two lists this service backs. Each migrates + seeds its own table.
	resources := []*resource{
		{pool: pool, table: "packing_items", path: "/items", seed: packingSeed},
		{pool: pool, table: "todo_items", path: "/todos", seed: todoSeed},
	}
	for _, rs := range resources {
		if err := rs.migrate(ctx); err != nil {
			log.Fatalf("migrate %s: %v", rs.table, err)
		}
		if err := rs.ensureSeed(ctx); err != nil {
			log.Fatalf("seed %s: %v", rs.table, err)
		}
		// Backfill section rows from whatever distinct item categories exist
		// (the seeded sections on first rollout, or the live set thereafter).
		if err := rs.ensureCategories(ctx); err != nil {
			log.Fatalf("ensure categories %s: %v", rs.table, err)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealthz)
	// The ingress strips the /van-trip-colorado-2026/api prefix, so the service
	// sees bare paths. Each resource registers its own /{base}, /{base}/reorder,
	// and /{base}/{id} routes.
	for _, rs := range resources {
		rs.register(mux)
	}

	addr := ":" + envOr("PORT", "8080")
	log.Printf("packing-api listening on %s", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve: %v", err)
	}
}

// register wires this resource's routes onto the mux. More specific paths
// (/reorder, /categories…) are registered too; ServeMux longest-prefix matching
// means they win over /{base}/ and aren't parsed as item ids by handleItemByID.
func (rs *resource) register(mux *http.ServeMux) {
	mux.HandleFunc(rs.path, rs.handleItems)              // GET (list), POST (create item)
	mux.HandleFunc(rs.path+"/reorder", rs.handleReorder) // POST: persist a new item order

	// Sections. The exact /categories and /categories/reorder paths beat the
	// /categories/ prefix, which in turn beats the bare /{base}/ item route.
	mux.HandleFunc(rs.path+"/categories", rs.handleCategories)               // GET? no — POST (create)
	mux.HandleFunc(rs.path+"/categories/reorder", rs.handleCategoryReorder)  // POST: persist section order
	mux.HandleFunc(rs.path+"/categories/", rs.handleCategoryByID)            // PATCH, DELETE on /categories/{id}

	mux.HandleFunc(rs.path+"/", rs.handleItemByID) // PATCH, DELETE on /{base}/{id}
}

// databaseURL builds a connection string. It prefers a full DATABASE_URL, else
// assembles one from the discrete POSTGRES_* vars the CNPG-reflected secret
// exposes (matching how mealie et al. consume it).
func databaseURL() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	u := url{
		user: envOr("POSTGRES_USER", "app"),
		pass: os.Getenv("POSTGRES_PASSWORD"),
		host: envOr("POSTGRES_SERVER", "postgres-rw.databases.svc.cluster.local"),
		port: envOr("POSTGRES_PORT", "5432"),
		db:   envOr("POSTGRES_DB", "vantrip"),
	}
	return u.String()
}

func waitForDB(ctx context.Context, pool *pgxpool.Pool) error {
	var lastErr error
	for i := 0; i < 30; i++ {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return nil
		}
		lastErr = err
		log.Printf("waiting for postgres (%d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	return lastErr
}

func (rs *resource) migrate(ctx context.Context) error {
	_, err := rs.pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %[1]s (
			id          BIGSERIAL PRIMARY KEY,
			category    TEXT        NOT NULL,
			label       TEXT        NOT NULL,
			checked     BOOLEAN     NOT NULL DEFAULT FALSE,
			position    INTEGER     NOT NULL DEFAULT 0,
			updated_by  TEXT        NOT NULL DEFAULT '',
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			deleted     BOOLEAN     NOT NULL DEFAULT FALSE
		);
		CREATE INDEX IF NOT EXISTS %[1]s_live_idx
			ON %[1]s (deleted, position);

		CREATE TABLE IF NOT EXISTS %[1]s_categories (
			id          BIGSERIAL PRIMARY KEY,
			name        TEXT        NOT NULL,
			position    INTEGER     NOT NULL DEFAULT 0,
			updated_by  TEXT        NOT NULL DEFAULT '',
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			deleted     BOOLEAN     NOT NULL DEFAULT FALSE
		);
		CREATE INDEX IF NOT EXISTS %[1]s_categories_live_idx
			ON %[1]s_categories (deleted, position);
	`, rs.table))
	return err
}

// catTable is the section table name for this resource, e.g.
// "packing_items_categories".
func (rs *resource) catTable() string { return rs.table + "_categories" }

// ensureCategories backfills section rows from the distinct live item
// categories that don't yet have one, ordered by where those items sit. It is
// idempotent: only categories with no live row are inserted, so it can run on
// every startup (turning the seeded sections into real rows on first rollout,
// and a no-op thereafter). It never resurrects a section the user deleted while
// items in it remain — but a DELETE of a section soft-deletes its items too, so
// that pairing holds.
func (rs *resource) ensureCategories(ctx context.Context) error {
	_, err := rs.pool.Exec(ctx, fmt.Sprintf(`
		INSERT INTO %[2]s (name, position)
		SELECT category, MIN(position)
		FROM %[1]s
		WHERE deleted = FALSE
		  AND category NOT IN (SELECT name FROM %[2]s WHERE deleted = FALSE)
		GROUP BY category
		ORDER BY MIN(position)
	`, rs.table, rs.catTable()))
	return err
}

// ensureSeed loads the initial list once, on a genuinely empty table. We key
// off a row count of zero (including soft-deleted rows) so that a user who
// deletes every item doesn't get the whole list resurrected on the next pod
// restart.
func (rs *resource) ensureSeed(ctx context.Context) error {
	var n int
	if err := rs.pool.QueryRow(ctx, fmt.Sprintf(`SELECT count(*) FROM %s`, rs.table)).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	insert := fmt.Sprintf(
		`INSERT INTO %s (category, label, checked, position) VALUES ($1, $2, $3, $4)`,
		rs.table,
	)
	batch := &pgx.Batch{}
	pos := 0
	for _, cat := range rs.seed {
		for _, it := range cat.Items {
			batch.Queue(insert, cat.Category, it.Label, it.Done, pos)
			pos++
		}
	}
	br := rs.pool.SendBatch(ctx, batch)
	defer br.Close()
	for i := 0; i < batch.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	log.Printf("seeded %d items into %s", pos, rs.table)
	return nil
}

// ---- handlers ----

func (s *server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (rs *resource) handleItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rs.listAll(w, r)
	case http.MethodPost:
		rs.createItem(w, r)
	default:
		methodNotAllowed(w, http.MethodGet, http.MethodPost)
	}
}

func (rs *resource) handleItemByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, rs.path+"/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid item id")
		return
	}
	switch r.Method {
	case http.MethodPatch:
		rs.patchItem(w, r, id)
	case http.MethodDelete:
		rs.deleteItem(w, r, id)
	default:
		methodNotAllowed(w, http.MethodPatch, http.MethodDelete)
	}
}

// listAll returns every live item and every live section, both ordered by
// (position). The client groups items under sections by name for display. This
// endpoint also doubles as the frontend's auth probe (a 200 here is the "you're
// signed in" signal, exactly like budget.json). Every mutating handler ends by
// calling this so the client reconciles the whole list in one round trip.
func (rs *resource) listAll(w http.ResponseWriter, r *http.Request) {
	items, err := rs.queryItems(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query failed")
		log.Printf("listAll items: %v", err)
		return
	}
	categories, err := rs.queryCategories(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query failed")
		log.Printf("listAll categories: %v", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "categories": categories})
}

func (rs *resource) queryItems(ctx context.Context) ([]Item, error) {
	rows, err := rs.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, category, label, checked, position, updated_by, updated_at
		FROM %s
		WHERE deleted = FALSE
		ORDER BY position, id
	`, rs.table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Item, 0, 128)
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Category, &it.Label, &it.Checked, &it.Position, &it.UpdatedBy, &it.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (rs *resource) queryCategories(ctx context.Context) ([]Category, error) {
	rows, err := rs.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, name, position, updated_by, updated_at
		FROM %s
		WHERE deleted = FALSE
		ORDER BY position, id
	`, rs.catTable()))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cats := make([]Category, 0, 32)
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Position, &c.UpdatedBy, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (rs *resource) createItem(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Category string `json:"category"`
		Label    string `json:"label"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	body.Category = strings.TrimSpace(body.Category)
	body.Label = strings.TrimSpace(body.Label)
	if body.Category == "" || body.Label == "" {
		writeError(w, http.StatusBadRequest, "category and label are required")
		return
	}

	// New items append to the end of their category. Computing position as
	// (max+1) keeps the global ordering stable without renumbering siblings.
	var it Item
	err := rs.pool.QueryRow(r.Context(), fmt.Sprintf(`
		INSERT INTO %[1]s (category, label, position, updated_by)
		VALUES ($1, $2, COALESCE((SELECT max(position) FROM %[1]s), 0) + 1, $3)
		RETURNING id, category, label, checked, position, updated_by, updated_at
	`, rs.table), body.Category, body.Label, userEmail(r)).
		Scan(&it.ID, &it.Category, &it.Label, &it.Checked, &it.Position, &it.UpdatedBy, &it.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "insert failed")
		log.Printf("createItem: %v", err)
		return
	}
	writeJSON(w, http.StatusCreated, it)
}

// patchItem applies a partial update. Any subset of {checked, label, category}
// may be present; absent fields are left untouched. Per-field updates are what
// let two people edit different items (or even the same item's different
// attributes) without clobbering each other.
func (rs *resource) patchItem(w http.ResponseWriter, r *http.Request, id int64) {
	var body struct {
		Checked  *bool   `json:"checked"`
		Label    *string `json:"label"`
		Category *string `json:"category"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Checked == nil && body.Label == nil && body.Category == nil {
		writeError(w, http.StatusBadRequest, "no updatable fields provided")
		return
	}
	if body.Label != nil {
		trimmed := strings.TrimSpace(*body.Label)
		if trimmed == "" {
			writeError(w, http.StatusBadRequest, "label cannot be empty")
			return
		}
		body.Label = &trimmed
	}
	if body.Category != nil {
		trimmed := strings.TrimSpace(*body.Category)
		if trimmed == "" {
			writeError(w, http.StatusBadRequest, "category cannot be empty")
			return
		}
		body.Category = &trimmed
	}

	// COALESCE($n, col) keeps the existing value when a field is omitted.
	var it Item
	err := rs.pool.QueryRow(r.Context(), fmt.Sprintf(`
		UPDATE %s SET
			checked    = COALESCE($2, checked),
			label      = COALESCE($3, label),
			category   = COALESCE($4, category),
			updated_by = $5,
			updated_at = now()
		WHERE id = $1 AND deleted = FALSE
		RETURNING id, category, label, checked, position, updated_by, updated_at
	`, rs.table), id, body.Checked, body.Label, body.Category, userEmail(r)).
		Scan(&it.ID, &it.Category, &it.Label, &it.Checked, &it.Position, &it.UpdatedBy, &it.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "update failed")
		log.Printf("patchItem: %v", err)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

// deleteItem soft-deletes so a row's id never gets reused and an accidental
// delete is recoverable directly in the DB if needed.
func (rs *resource) deleteItem(w http.ResponseWriter, r *http.Request, id int64) {
	tag, err := rs.pool.Exec(r.Context(), fmt.Sprintf(`
		UPDATE %s
		SET deleted = TRUE, updated_by = $2, updated_at = now()
		WHERE id = $1 AND deleted = FALSE
	`, rs.table), id, userEmail(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "delete failed")
		log.Printf("deleteItem: %v", err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rs *resource) handleReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	rs.reorderItems(w, r)
}

// reorderItems persists a new ordering. The client sends the complete list of
// live item ids in their desired display order; we rewrite position = index for
// each in a single transaction so the global ORDER BY position reflects the new
// order. Ids not present are left untouched (their positions simply sort after,
// preserving their relative order), and unknown ids are ignored.
func (rs *resource) reorderItems(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if len(body.IDs) == 0 {
		writeError(w, http.StatusBadRequest, "ids are required")
		return
	}

	tx, err := rs.pool.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "reorder failed")
		log.Printf("reorderItems begin: %v", err)
		return
	}
	defer tx.Rollback(r.Context())

	email := userEmail(r)
	update := fmt.Sprintf(`
		UPDATE %s
		SET position = $2, updated_by = $3, updated_at = now()
		WHERE id = $1 AND deleted = FALSE
	`, rs.table)
	batch := &pgx.Batch{}
	for i, id := range body.IDs {
		batch.Queue(update, id, i, email)
	}
	br := tx.SendBatch(r.Context(), batch)
	for range body.IDs {
		if _, err := br.Exec(); err != nil {
			br.Close()
			writeError(w, http.StatusInternalServerError, "reorder failed")
			log.Printf("reorderItems exec: %v", err)
			return
		}
	}
	if err := br.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "reorder failed")
		log.Printf("reorderItems close: %v", err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "reorder failed")
		log.Printf("reorderItems commit: %v", err)
		return
	}

	// Return the freshly ordered list so the client can reconcile in one round
	// trip rather than waiting for the next poll.
	rs.listAll(w, r)
}

// ---- category handlers ----

func (rs *resource) handleCategories(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	rs.createCategory(w, r)
}

func (rs *resource) handleCategoryByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, rs.path+"/categories/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid category id")
		return
	}
	switch r.Method {
	case http.MethodPatch:
		rs.renameCategory(w, r, id)
	case http.MethodDelete:
		rs.deleteCategory(w, r, id)
	default:
		methodNotAllowed(w, http.MethodPatch, http.MethodDelete)
	}
}

func (rs *resource) handleCategoryReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	rs.reorderCategories(w, r)
}

// createCategory appends a new (empty) section. A section is just a name; items
// join it by carrying the same category string. Duplicate live names are
// rejected so two sections can't disagree about which items they hold.
func (rs *resource) createCategory(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	var exists bool
	if err := rs.pool.QueryRow(r.Context(), fmt.Sprintf(
		`SELECT EXISTS (SELECT 1 FROM %s WHERE name = $1 AND deleted = FALSE)`, rs.catTable(),
	), body.Name).Scan(&exists); err != nil {
		writeError(w, http.StatusInternalServerError, "insert failed")
		log.Printf("createCategory exists: %v", err)
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "a section with that name already exists")
		return
	}

	if _, err := rs.pool.Exec(r.Context(), fmt.Sprintf(`
		INSERT INTO %[1]s (name, position, updated_by)
		VALUES ($1, COALESCE((SELECT max(position) FROM %[1]s), 0) + 1, $2)
	`, rs.catTable()), body.Name, userEmail(r)); err != nil {
		writeError(w, http.StatusInternalServerError, "insert failed")
		log.Printf("createCategory: %v", err)
		return
	}
	rs.listAll(w, r)
}

// renameCategory renames a section and, in the same transaction, bulk-renames
// every live item that pointed at the old name — so items follow their section
// and the name-keyed join stays consistent.
func (rs *resource) renameCategory(w http.ResponseWriter, r *http.Request, id int64) {
	var body struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	tx, err := rs.pool.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "rename failed")
		log.Printf("renameCategory begin: %v", err)
		return
	}
	defer tx.Rollback(r.Context())

	// Look up the current name (and lock the row) so we know what to rebind the
	// items from.
	var oldName string
	err = tx.QueryRow(r.Context(), fmt.Sprintf(
		`SELECT name FROM %s WHERE id = $1 AND deleted = FALSE FOR UPDATE`, rs.catTable(),
	), id).Scan(&oldName)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "section not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "rename failed")
		log.Printf("renameCategory lookup: %v", err)
		return
	}
	if body.Name == oldName {
		// No-op rename; return current state without touching rows.
		rs.listAll(w, r)
		return
	}

	// Reject a collision with another live section.
	var clash bool
	if err := tx.QueryRow(r.Context(), fmt.Sprintf(
		`SELECT EXISTS (SELECT 1 FROM %s WHERE name = $1 AND deleted = FALSE AND id <> $2)`, rs.catTable(),
	), body.Name, id).Scan(&clash); err != nil {
		writeError(w, http.StatusInternalServerError, "rename failed")
		log.Printf("renameCategory clash: %v", err)
		return
	}
	if clash {
		writeError(w, http.StatusConflict, "a section with that name already exists")
		return
	}

	email := userEmail(r)
	if _, err := tx.Exec(r.Context(), fmt.Sprintf(`
		UPDATE %s SET name = $2, updated_by = $3, updated_at = now() WHERE id = $1
	`, rs.catTable()), id, body.Name, email); err != nil {
		writeError(w, http.StatusInternalServerError, "rename failed")
		log.Printf("renameCategory update cat: %v", err)
		return
	}
	if _, err := tx.Exec(r.Context(), fmt.Sprintf(`
		UPDATE %s SET category = $2, updated_by = $3, updated_at = now()
		WHERE category = $1 AND deleted = FALSE
	`, rs.table), oldName, body.Name, email); err != nil {
		writeError(w, http.StatusInternalServerError, "rename failed")
		log.Printf("renameCategory update items: %v", err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "rename failed")
		log.Printf("renameCategory commit: %v", err)
		return
	}
	rs.listAll(w, r)
}

// deleteCategory soft-deletes a section and, in the same transaction, every live
// item in it. Deleting a whole section is a deliberate destructive act (the
// frontend gates it behind a drag-to-trash gesture); taking the items with it
// keeps the name-keyed model consistent and prevents ensureCategories from
// resurrecting the section on the next restart from orphaned items.
func (rs *resource) deleteCategory(w http.ResponseWriter, r *http.Request, id int64) {
	tx, err := rs.pool.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "delete failed")
		log.Printf("deleteCategory begin: %v", err)
		return
	}
	defer tx.Rollback(r.Context())

	email := userEmail(r)
	var name string
	err = tx.QueryRow(r.Context(), fmt.Sprintf(`
		UPDATE %s SET deleted = TRUE, updated_by = $2, updated_at = now()
		WHERE id = $1 AND deleted = FALSE
		RETURNING name
	`, rs.catTable()), id, email).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "section not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "delete failed")
		log.Printf("deleteCategory cat: %v", err)
		return
	}
	if _, err := tx.Exec(r.Context(), fmt.Sprintf(`
		UPDATE %s SET deleted = TRUE, updated_by = $2, updated_at = now()
		WHERE category = $1 AND deleted = FALSE
	`, rs.table), name, email); err != nil {
		writeError(w, http.StatusInternalServerError, "delete failed")
		log.Printf("deleteCategory items: %v", err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "delete failed")
		log.Printf("deleteCategory commit: %v", err)
		return
	}
	rs.listAll(w, r)
}

// reorderCategories persists a new section order, mirroring reorderItems:
// position = index across the supplied ids, in one transaction.
func (rs *resource) reorderCategories(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if len(body.IDs) == 0 {
		writeError(w, http.StatusBadRequest, "ids are required")
		return
	}

	tx, err := rs.pool.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "reorder failed")
		log.Printf("reorderCategories begin: %v", err)
		return
	}
	defer tx.Rollback(r.Context())

	email := userEmail(r)
	update := fmt.Sprintf(`
		UPDATE %s SET position = $2, updated_by = $3, updated_at = now()
		WHERE id = $1 AND deleted = FALSE
	`, rs.catTable())
	batch := &pgx.Batch{}
	for i, id := range body.IDs {
		batch.Queue(update, id, i, email)
	}
	br := tx.SendBatch(r.Context(), batch)
	for range body.IDs {
		if _, err := br.Exec(); err != nil {
			br.Close()
			writeError(w, http.StatusInternalServerError, "reorder failed")
			log.Printf("reorderCategories exec: %v", err)
			return
		}
	}
	if err := br.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "reorder failed")
		log.Printf("reorderCategories close: %v", err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "reorder failed")
		log.Printf("reorderCategories commit: %v", err)
		return
	}
	rs.listAll(w, r)
}

// ---- helpers ----

// userEmail reads the identity oauth2-proxy forwards. Empty when running
// locally without the proxy; that's fine — it's only a provenance stamp.
func userEmail(r *http.Request) string {
	return r.Header.Get("X-Auth-Request-Email")
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func methodNotAllowed(w http.ResponseWriter, allowed ...string) {
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		// Skip health-check noise.
		if r.URL.Path != "/healthz" {
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
		}
	})
}

// url assembles a libpq connection string with proper escaping for the
// password (which can contain URL-unsafe characters from the CNPG secret).
type url struct {
	user, pass, host, port, db string
}

func (u url) String() string {
	// key/value DSN avoids having to percent-encode the password.
	var b strings.Builder
	b.WriteString("host=" + u.host)
	b.WriteString(" port=" + u.port)
	b.WriteString(" user=" + u.user)
	if u.pass != "" {
		b.WriteString(" password=" + u.pass)
	}
	b.WriteString(" dbname=" + u.db)
	// CNPG's default pg_hba serves TLS; `prefer` negotiates SSL when offered
	// and falls back to plaintext for a local dev Postgres that has none.
	b.WriteString(" sslmode=" + envOr("POSTGRES_SSLMODE", "prefer"))
	return b.String()
}
