package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"mcd-mld-studio/internal/studio"
)

//go:embed web
var webFS embed.FS

type server struct {
	mu       sync.Mutex
	state    studio.State
	dataFile string
	stop     func()
}

func newServer(dataFile string) *server {
	s := &server{dataFile: dataFile}
	if raw, err := os.ReadFile(dataFile); err == nil {
		if schema, ok := studio.ParseStoredSchema(raw); ok {
			s.state = studio.NewState(schema)
			return s
		}
	}
	s.state = studio.NewState(studio.CreateSampleSchema())
	return s
}

func (s *server) persist() {
	if s.dataFile == "" {
		return
	}
	raw, err := json.MarshalIndent(s.state.Schema, "", "  ")
	if err != nil {
		return
	}
	tmp := s.dataFile + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, s.dataFile)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *server) applySchema(schema studio.Schema) studio.StateView {
	raw, _ := json.Marshal(schema)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = s.state.Apply(studio.Action{Type: "load", Schema: raw})
	s.persist()
	return s.state.View()
}

func (s *server) handleMeta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"attributeTypes": studio.AttributeTypes,
		"cardinalities":  studio.Cardinalities,
		"dialects":       studio.Dialects,
	})
}

func (s *server) handleState(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.state.View())
}

func allowSameOrigin(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || origin == "http://"+r.Host || origin == "https://"+r.Host {
		return true
	}
	writeError(w, http.StatusForbidden, "forbidden")
	return false
}

func (s *server) handleAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !allowSameOrigin(w, r) {
		return
	}
	var action studio.Action
	if err := json.NewDecoder(r.Body).Decode(&action); err != nil {
		writeError(w, http.StatusBadRequest, "invalid action")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = s.state.Apply(action)
	s.persist()
	writeJSON(w, http.StatusOK, s.state.View())
}

func parseImportedFile(raw []byte, filename string) (studio.Schema, error) {
	schema, fromSQL, err := studio.ParseImport(raw)
	if err != nil {
		return studio.Schema{}, err
	}
	if fromSQL && strings.TrimSpace(filename) != "" {
		base := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
		if base != "" {
			schema.Name = base
		}
	}
	return schema, nil
}

func (s *server) handleImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !allowSameOrigin(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "file too large")
			return
		}
		writeError(w, http.StatusBadRequest, "cannot read file")
		return
	}
	schema, err := parseImportedFile(body, r.URL.Query().Get("name"))
	if err != nil {
		code := "invalid schema"
		if errors.Is(err, studio.ErrInvalidJSON) {
			code = "invalid json"
		} else if errors.Is(err, studio.ErrInvalidSQL) {
			code = "invalid sql"
		}
		writeError(w, http.StatusBadRequest, code)
		return
	}
	writeJSON(w, http.StatusOK, s.applySchema(schema))
}

func (s *server) handleSample(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !allowSameOrigin(w, r) {
		return
	}
	writeJSON(w, http.StatusOK, s.applySchema(studio.CreateSampleSchema()))
}

func (s *server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !allowSameOrigin(w, r) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"stopping": true})
	if s.stop != nil {
		s.stop()
	}
}

func (s *server) handleMld(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	schema := s.state.Schema
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, studio.BuildMld(schema))
}

func (s *server) handleSql(w http.ResponseWriter, r *http.Request) {
	dialect := studio.SqlDialect(r.URL.Query().Get("dialect"))
	if dialect == "" {
		dialect = studio.DialectPostgres
	}
	s.mu.Lock()
	schema := s.state.Schema
	s.mu.Unlock()
	mld := studio.BuildMld(schema)
	writeJSON(w, http.StatusOK, map[string]string{
		"sql":     studio.GenerateSql(mld, dialect),
		"dialect": string(dialect),
	})
}

func handleStatic(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	if name != "index.html" && name != "styles.css" && name != "app.js" {
		http.NotFound(w, r)
		return
	}
	raw, err := webFS.ReadFile("web/" + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch filepath.Ext(name) {
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	default:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(raw)
}

func newMux(s *server) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/meta", s.handleMeta)
	mux.HandleFunc("/api/state", s.handleState)
	mux.HandleFunc("/api/action", s.handleAction)
	mux.HandleFunc("/api/import", s.handleImport)
	mux.HandleFunc("/api/sample", s.handleSample)
	mux.HandleFunc("/api/shutdown", s.handleShutdown)
	mux.HandleFunc("/api/mld", s.handleMld)
	mux.HandleFunc("/api/sql", s.handleSql)
	mux.HandleFunc("/", handleStatic)
	return mux
}

func main() {
	noBrowserFlag := flag.Bool("no-browser", false, "ne pas ouvrir le navigateur au démarrage")
	flag.Parse()
	noBrowser := *noBrowserFlag || strings.TrimSpace(os.Getenv("STUDIO_NO_BROWSER")) != ""
	filePath := ""
	if args := flag.Args(); len(args) > 0 {
		filePath = args[0]
	}
	if err := runDesktop(noBrowser, filePath); err != nil {
		log.Fatal(err)
	}
}
