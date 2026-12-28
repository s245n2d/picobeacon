package main

import (
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/s245n2d/picobeacon/internal/monitor"
)

//go:embed web/*
var webFS embed.FS

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dataFile := flag.String("data", "data/monitors.json", "Path to monitors JSON file")
	flag.Parse()

	store, err := monitor.NewStore(*dataFile)
	if err != nil {
		log.Fatalf("failed to init store: %v", err)
	}

	// Start background monitoring loop
	go runScheduler(store)

	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/monitors", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			publicOnly := r.URL.Query().Get("public") == "true"
			writeJSON(w, http.StatusOK, store.List(publicOnly))
		case http.MethodPost:
			var req struct {
				Name        string `json:"name"`
				URL         string `json:"url"`
				IntervalSec int    `json:"interval_sec"`
				WebhookURL  string `json:"webhook_url"`
				Public      bool   `json:"public"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.URL) == "" {
				http.Error(w, "name and url are required", http.StatusBadRequest)
				return
			}
			m, err := store.Add(req.Name, req.URL, req.IntervalSec, req.WebhookURL, req.Public)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			// Run immediate first check
			go func(mon *monitor.Monitor) {
				hb := monitor.CheckHTTP(mon.URL)
				store.RecordHeartbeat(mon.ID, hb)
			}(m)
			writeJSON(w, http.StatusCreated, m)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/monitors/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/api/monitors/")
		if id == "" {
			http.Error(w, "missing id", http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodDelete {
			if err := store.Delete(id); err != nil {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	// Static Web UI
	subFS, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", http.FileServer(http.FS(subFS)))

	log.Printf("PicoBeacon listening on http://localhost%s", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}

func runScheduler(store *monitor.Store) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()
		for _, m := range store.List(false) {
			if !m.Active {
				continue
			}
			due := m.LastCheckedAt == nil || now.Sub(*m.LastCheckedAt) >= time.Duration(m.IntervalSec)*time.Second
			if due {
				go func(mon *monitor.Monitor) {
					hb := monitor.CheckHTTP(mon.URL)
					changed, webhook, name, targetURL := store.RecordHeartbeat(mon.ID, hb)
					if changed {
						monitor.SendWebhook(webhook, name, targetURL, hb.Up, hb.Message)
					}
				}(m)
			}
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
