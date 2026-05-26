package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Bug struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

var db *sql.DB

func initDB(path string) error {
	var err error
	db, err = sql.Open("sqlite3", path)
	if err != nil {
		return err
	}
	schema := `
	CREATE TABLE IF NOT EXISTS bugs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		severity TEXT NOT NULL DEFAULT 'low',
		status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_bugs_status ON bugs(status);
	CREATE INDEX IF NOT EXISTS idx_bugs_title ON bugs(title);`
	_, err = db.Exec(schema)
	return err
}

func validSeverity(s string) bool {
	switch s {
	case "low", "medium", "high", "critical":
		return true
	}
	return false
}

func validStatus(s string) bool {
	switch s {
	case "pending", "processing", "fixed", "closed":
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func listBugs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	status := strings.TrimSpace(q.Get("status"))
	keyword := strings.TrimSpace(q.Get("q"))

	where := []string{"1=1"}
	args := []interface{}{}
	if status != "" && validStatus(status) {
		where = append(where, "status = ?")
		args = append(args, status)
	}
	if keyword != "" {
		where = append(where, "title LIKE ?")
		args = append(args, "%"+keyword+"%")
	}

	rows, err := db.Query(`SELECT id, title, description, severity, status, created_at, updated_at
		FROM bugs WHERE `+strings.Join(where, " AND ")+` ORDER BY id DESC`, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	bugs := make([]Bug, 0)
	for rows.Next() {
		var b Bug
		if err := rows.Scan(&b.ID, &b.Title, &b.Description, &b.Severity, &b.Status, &b.CreatedAt, &b.UpdatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		bugs = append(bugs, b)
	}
	writeJSON(w, http.StatusOK, bugs)
}

func createBug(w http.ResponseWriter, r *http.Request) {
	var b Bug
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	b.Title = strings.TrimSpace(b.Title)
	if b.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if !validSeverity(b.Severity) {
		writeError(w, http.StatusBadRequest, "invalid severity, allowed: low/medium/high/critical")
		return
	}
	if !validStatus(b.Status) {
		writeError(w, http.StatusBadRequest, "invalid status, allowed: pending/processing/fixed/closed")
		return
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := db.Exec(`INSERT INTO bugs (title, description, severity, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		b.Title, b.Description, b.Severity, b.Status, now, now)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	b.ID = int(id)
	b.CreatedAt = now
	b.UpdatedAt = now
	writeJSON(w, http.StatusCreated, b)
}

func updateBug(w http.ResponseWriter, r *http.Request, id int) {
	var payload struct {
		Status string `json:"status"`
		Title  string `json:"title"`
		Description string `json:"description"`
		Severity string `json:"severity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if payload.Status != "" && !validStatus(payload.Status) {
		writeError(w, http.StatusBadRequest, "invalid status")
		return
	}
	if payload.Severity != "" && !validSeverity(payload.Severity) {
		writeError(w, http.StatusBadRequest, "invalid severity")
		return
	}

	now := time.Now().Format("2006-01-02 15:04:05")

	// Build update dynamically
	sets := []string{"updated_at = ?"}
	args := []interface{}{now}
	if strings.TrimSpace(payload.Title) != "" {
		sets = append(sets, "title = ?")
		args = append(args, strings.TrimSpace(payload.Title))
	}
	if payload.Description != "" {
		sets = append(sets, "description = ?")
		args = append(args, payload.Description)
	}
	if payload.Severity != "" {
		sets = append(sets, "severity = ?")
		args = append(args, payload.Severity)
	}
	if payload.Status != "" {
		sets = append(sets, "status = ?")
		args = append(args, payload.Status)
	}
	args = append(args, id)

	_, err := db.Exec("UPDATE bugs SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var b Bug
	err = db.QueryRow(`SELECT id, title, description, severity, status, created_at, updated_at FROM bugs WHERE id = ?`, id).
		Scan(&b.ID, &b.Title, &b.Description, &b.Severity, &b.Status, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "bug not found")
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func deleteBug(w http.ResponseWriter, r *http.Request, id int) {
	res, err := db.Exec(`DELETE FROM bugs WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "bug not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleBugs(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/bugs")
	path = strings.TrimPrefix(path, "/")

	switch r.Method {
	case http.MethodGet:
		if path == "" {
			listBugs(w, r)
			return
		}
		writeError(w, http.StatusNotFound, "not found")
	case http.MethodPost:
		if path == "" {
			createBug(w, r)
			return
		}
		writeError(w, http.StatusNotFound, "not found")
	case http.MethodPut, http.MethodPatch:
		id, err := strconv.Atoi(path)
		if err != nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		updateBug(w, r, id)
	case http.MethodDelete:
		id, err := strconv.Atoi(path)
		if err != nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		deleteBug(w, r, id)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func main() {
	dbPath := "bugboard.db"
	if v := os.Getenv("BUGBOARD_DB"); v != "" {
		dbPath = v
	}
	if err := initDB(dbPath); err != nil {
		log.Fatalf("init db failed: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/bugs", handleBugs)
	mux.HandleFunc("/api/bugs/", handleBugs)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./static/index.html")
			return
		}
		http.FileServer(http.Dir("./static")).ServeHTTP(w, r)
	})

	addr := ":8080"
	log.Printf("bugboard server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
