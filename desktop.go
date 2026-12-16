package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var userConfigDir = os.UserConfigDir

func appConfigDir() string {
	dir, err := userConfigDir()
	if err != nil || strings.TrimSpace(dir) == "" {
		return ""
	}
	return filepath.Join(dir, "mcd-mld-studio")
}

func resolveDataFile() string {
	if dataFile := strings.TrimSpace(os.Getenv("STUDIO_DATA")); dataFile != "" {
		return dataFile
	}
	dir := appConfigDir()
	if dir == "" {
		return "mcd-mld-studio.json"
	}
	dataFile := filepath.Join(dir, "mcd-mld-studio.json")
	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		if raw, readErr := os.ReadFile("mcd-mld-studio.json"); readErr == nil {
			if os.MkdirAll(dir, 0o755) == nil {
				_ = os.WriteFile(dataFile, raw, 0o644)
			}
		}
	}
	return dataFile
}

func instancePortPath() string {
	dir := appConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "instance-port")
}

func readPortFile(path string) string {
	if path == "" {
		return ""
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	port, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || port < 1 || port > 65535 {
		return ""
	}
	return strconv.Itoa(port)
}

func writePortFile(path, port string) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(port+"\n"), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func removePortFile(path, port string) {
	if path == "" {
		return
	}
	if raw, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(raw)) != port {
		return
	}
	_ = os.Remove(path)
}

func browserCommands(url string) [][]string {
	switch runtime.GOOS {
	case "darwin":
		return [][]string{{"open", url}}
	case "windows":
		return [][]string{{"rundll32", "url.dll,FileProtocolHandler", url}}
	default:
		return [][]string{
			{"xdg-open", url},
			{"gio", "open", url},
			{"sensible-browser", url},
		}
	}
}

func openBrowser(url string, noBrowser bool) {
	if noBrowser {
		return
	}
	for _, args := range browserCommands(url) {
		cmd := exec.Command(args[0], args[1:]...)
		if err := cmd.Start(); err != nil {
			continue
		}
		go func(cmd *exec.Cmd) { _ = cmd.Wait() }(cmd)
		return
	}
	log.Printf("Impossible d'ouvrir le navigateur.")
	log.Printf("Ouvrez %s dans votre navigateur.", url)
}

func isStudioRunning(baseURL string) bool {
	client := &http.Client{Timeout: 300 * time.Millisecond}
	resp, err := client.Get(baseURL + "/api/meta")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var meta struct {
		AttributeTypes []json.RawMessage `json:"attributeTypes"`
	}
	return json.NewDecoder(resp.Body).Decode(&meta) == nil && len(meta.AttributeTypes) > 0
}

func rememberListenerPort(ln net.Listener, explicitPort bool) {
	if explicitPort {
		return
	}
	path := instancePortPath()
	if path == "" {
		return
	}
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		return
	}
	if err := writePortFile(path, port); err != nil {
		log.Printf("Impossible d'enregistrer le port local : %v", err)
	}
}

func listenLocal(port string, explicitPort bool) (net.Listener, string, error) {
	if !explicitPort {
		path := instancePortPath()
		if stored := readPortFile(path); stored != "" {
			url := "http://" + net.JoinHostPort("127.0.0.1", stored)
			if isStudioRunning(url) {
				return nil, url, nil
			}
			removePortFile(path, stored)
		}
	}

	addr := net.JoinHostPort("127.0.0.1", port)
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		rememberListenerPort(ln, explicitPort)
		return ln, "", nil
	}
	if explicitPort {
		return nil, "", err
	}
	defaultURL := "http://" + addr
	if isStudioRunning(defaultURL) {
		return nil, defaultURL, nil
	}
	ln, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", err
	}
	rememberListenerPort(ln, explicitPort)
	return ln, "", nil
}

func loadFileIntoServer(s *server, filePath string) error {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	schema, err := parseImportedFile(raw, filePath)
	if err != nil {
		return err
	}
	s.applySchema(schema)
	return nil
}

func sendFileToInstance(baseURL, filePath string) error {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	endpoint := baseURL + "/api/import?name=" + url.QueryEscape(filepath.Base(filePath))
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("import failed with status %d", resp.StatusCode)
	}
	return nil
}

func runDesktop(noBrowser bool, filePath string) error {
	port := strings.TrimSpace(os.Getenv("PORT"))
	explicitPort := port != ""
	if !explicitPort {
		port = "5173"
	}
	ln, existingURL, err := listenLocal(port, explicitPort)
	if existingURL != "" {
		if filePath != "" {
			if err := sendFileToInstance(existingURL, filePath); err != nil {
				log.Printf("Impossible d'ouvrir %s : %v", filePath, err)
			}
		}
		log.Printf("MCD/MLD Studio est déjà ouvert : %s", existingURL)
		openBrowser(existingURL, noBrowser)
		return nil
	}
	if err != nil {
		return err
	}

	_, listenerPort, _ := net.SplitHostPort(ln.Addr().String())
	if !explicitPort {
		defer removePortFile(instancePortPath(), listenerPort)
	}

	dataFile := resolveDataFile()
	if dir := filepath.Dir(dataFile); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Printf("Impossible de créer le dossier de données %s : %v", dir, err)
		}
	}
	s := newServer(dataFile)
	if filePath != "" {
		if err := loadFileIntoServer(s, filePath); err != nil {
			log.Printf("Impossible d'ouvrir %s : %v", filePath, err)
		}
	}
	stop := make(chan struct{}, 1)
	s.stop = func() {
		select {
		case stop <- struct{}{}:
		default:
		}
	}

	url := "http://" + ln.Addr().String()
	log.Printf("MCD/MLD Studio (Go) : %s", url)
	log.Printf("Données : %s", dataFile)

	srv := &http.Server{Handler: newMux(s)}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, shutdownSignals...)
	defer signal.Stop(signals)
	go func() {
		select {
		case <-signals:
		case <-stop:
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	openBrowser(url, noBrowser)
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
