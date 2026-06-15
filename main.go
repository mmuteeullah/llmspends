package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"llmspends/providers"
)

//go:embed static
var staticFiles embed.FS

func main() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	// Auto-detect available provider directories
	registry := providers.DefaultRegistry()
	var defaultDirs []string
	for _, p := range registry.All() {
		for _, baseDir := range p.Info().BaseDirs {
			fullPath := filepath.Join(homeDir, baseDir)
			if info, err := os.Stat(fullPath); err == nil && info.IsDir() {
				defaultDirs = append(defaultDirs, fullPath)
			}
		}
	}
	// Fallback to Claude projects dir if nothing detected
	if len(defaultDirs) == 0 {
		defaultDirs = []string{filepath.Join(homeDir, ".claude", "projects")}
	}

	port := flag.Int("port", 8080, "HTTP server port")
	dir := flag.String("dir", "", "Path to scan for LLM logs (auto-detects if not set)")
	noBrowser := flag.Bool("no-browser", false, "Don't open browser automatically")
	flag.Parse()

	scanDirs := defaultDirs
	if *dir != "" {
		scanDirs = []string{*dir}
	}

	srv := NewServer(scanDirs, registry)
	log.Printf("Scanning %s ...", strings.Join(scanDirs, ", "))
	if err := srv.LoadData(); err != nil {
		log.Fatalf("Failed to parse data: %v", err)
	}

	srv.mu.RLock()
	log.Printf("Loaded %d files, %d projects, %d sessions in %dms",
		srv.data.FileCount,
		srv.data.Summary.ProjectCount,
		srv.data.Summary.SessionCount,
		srv.data.ParseTimeMs,
	)
	srv.mu.RUnlock()

	// Routes
	http.HandleFunc("/api/data", srv.HandleData)
	http.HandleFunc("/api/refresh", srv.HandleRefresh)

	// Static files
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("/", http.FileServer(http.FS(staticFS)))

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	url := fmt.Sprintf("http://localhost:%d", *port)
	log.Printf("Dashboard: %s", url)

	if !*noBrowser {
		go openBrowser(url)
	}

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	cmd.Run()
}
