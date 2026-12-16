package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandleShutdown(t *testing.T) {
	stopped := 0
	s := &server{stop: func() { stopped++ }}

	rec := httptest.NewRecorder()
	s.handleShutdown(rec, httptest.NewRequest(http.MethodGet, "/api/shutdown", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET shutdown status = %d, want 405", rec.Code)
	}
	if stopped != 0 {
		t.Fatalf("GET shutdown called stop %d times, want 0", stopped)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/shutdown", nil)
	req.Header.Set("Origin", "http://evil.example")
	rec = httptest.NewRecorder()
	s.handleShutdown(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin shutdown status = %d, want 403", rec.Code)
	}
	if stopped != 0 {
		t.Fatalf("cross-origin shutdown called stop %d times, want 0", stopped)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/shutdown", nil)
	req.Header.Set("Origin", "http://"+req.Host)
	rec = httptest.NewRecorder()
	s.handleShutdown(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("same-origin shutdown status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"stopping":true`) {
		t.Fatalf("shutdown body = %q", rec.Body.String())
	}
	if stopped != 1 {
		t.Fatalf("shutdown called stop %d times, want 1", stopped)
	}
}

func TestListenLocalReusesFallbackInstance(t *testing.T) {
	oldConfigDir := userConfigDir
	configDir := t.TempDir()
	userConfigDir = func() (string, error) { return configDir, nil }
	defer func() { userConfigDir = oldConfigDir }()

	busy := httptest.NewServer(http.NotFoundHandler())
	defer busy.Close()
	_, busyPort, err := net.SplitHostPort(strings.TrimPrefix(busy.URL, "http://"))
	if err != nil {
		t.Fatalf("parse busy test server address: %v", err)
	}

	fallback, existingURL, err := listenLocal(busyPort, false)
	if err != nil {
		t.Fatalf("first listenLocal: %v", err)
	}
	if existingURL != "" {
		t.Fatalf("first listenLocal returned existing URL %q", existingURL)
	}
	if fallback == nil {
		t.Fatal("first listenLocal returned no listener")
	}
	defer fallback.Close()
	_, fallbackPort, err := net.SplitHostPort(fallback.Addr().String())
	if err != nil {
		t.Fatalf("parse fallback address: %v", err)
	}
	if got := readPortFile(instancePortPath()); got != fallbackPort {
		t.Fatalf("stored port = %q, want %q", got, fallbackPort)
	}

	fallbackServer := &http.Server{Handler: newMux(&server{})}
	go func() { _ = fallbackServer.Serve(fallback) }()
	defer fallbackServer.Close()

	// The default port is free again. The second launch must still reuse the
	// instance that is already running on its fallback port.
	busy.Close()
	secondListener, secondURL, err := listenLocal(busyPort, false)
	if err != nil {
		t.Fatalf("second listenLocal: %v", err)
	}
	if secondListener != nil {
		secondListener.Close()
		t.Fatal("second listenLocal started a new listener instead of reusing the fallback instance")
	}
	wantURL := "http://" + net.JoinHostPort("127.0.0.1", fallbackPort)
	if secondURL != wantURL {
		t.Fatalf("second listenLocal URL = %q, want %q", secondURL, wantURL)
	}
}

func TestOpenFileInNewAndExistingInstance(t *testing.T) {
	tmp := t.TempDir()
	sqlPath := filepath.Join(tmp, "boutique.sql")
	sql := "CREATE TABLE clients (id INT PRIMARY KEY, name VARCHAR(40));"
	if err := os.WriteFile(sqlPath, []byte(sql), 0o644); err != nil {
		t.Fatalf("write SQL file: %v", err)
	}

	s := newServer(filepath.Join(tmp, "data.json"))
	if err := loadFileIntoServer(s, sqlPath); err != nil {
		t.Fatalf("loadFileIntoServer: %v", err)
	}
	if s.state.Schema.Name != "boutique" || len(s.state.Schema.Entities) != 1 {
		t.Fatalf("loaded schema = %q with %d entities", s.state.Schema.Name, len(s.state.Schema.Entities))
	}

	looPath := filepath.Join(tmp, "autre.loo")
	loo := s.state.Schema
	loo.Name = "Loo importé"
	raw, err := json.Marshal(loo)
	if err != nil {
		t.Fatalf("marshal .loo schema: %v", err)
	}
	if err := os.WriteFile(looPath, raw, 0o644); err != nil {
		t.Fatalf("write .loo file: %v", err)
	}

	httpServer := httptest.NewServer(newMux(s))
	defer httpServer.Close()
	if err := sendFileToInstance(httpServer.URL, looPath); err != nil {
		t.Fatalf("sendFileToInstance: %v", err)
	}
	s.mu.Lock()
	name := s.state.Schema.Name
	s.mu.Unlock()
	if name != "Loo importé" {
		t.Fatalf("existing instance schema name = %q, want Loo importé", name)
	}
}

func TestPortFileHandling(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "instance-port")
	if got := readPortFile(path); got != "" {
		t.Fatalf("read missing port file = %q, want empty", got)
	}
	if err := writePortFile(path, "5180"); err != nil {
		t.Fatalf("writePortFile: %v", err)
	}
	if got := readPortFile(path); got != "5180" {
		t.Fatalf("read port file = %q, want 5180", got)
	}
	removePortFile(path, "5173")
	if got := readPortFile(path); got != "5180" {
		t.Fatalf("mismatched remove changed port file to %q", got)
	}
	removePortFile(path, "5180")
	if got := readPortFile(path); got != "" {
		t.Fatalf("removed port file still reads %q", got)
	}
}
