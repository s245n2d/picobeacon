package monitor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxHeartbeats = 50

type Heartbeat struct {
	Timestamp  time.Time `json:"timestamp"`
	Up         bool      `json:"up"`
	StatusCode int       `json:"status_code"`
	LatencyMs  int64     `json:"latency_ms"`
	Message    string    `json:"message,omitempty"`
}

type Monitor struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	Type           string      `json:"type"` // "http" or "tcp"
	URL            string      `json:"url"`
	IntervalSec    int         `json:"interval_sec"`
	WebhookURL     string      `json:"webhook_url,omitempty"`
	Active         bool        `json:"active"`
	Public         bool        `json:"public"`
	Up             bool        `json:"up"`
	SSLDaysLeft    *int        `json:"ssl_days_left,omitempty"`
	LastCheckedAt  *time.Time  `json:"last_checked_at,omitempty"`
	LastLatencyMs  int64       `json:"last_latency_ms"`
	UptimePercent  float64     `json:"uptime_percent"`
	Heartbeats     []Heartbeat `json:"heartbeats"`
}

type Store struct {
	mu       sync.RWMutex
	filePath string
	monitors map[string]*Monitor
	order    []string
}

func NewStore(filePath string) (*Store, error) {
	s := &Store{
		filePath: filePath,
		monitors: make(map[string]*Monitor),
		order:    []string{},
	}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}
	var list []*Monitor
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	for _, m := range list {
		s.monitors[m.ID] = m
		s.order = append(s.order, m.ID)
	}
	return nil
}

func (s *Store) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return err
	}
	list := make([]*Monitor, 0, len(s.order))
	for _, id := range s.order {
		if m, ok := s.monitors[id]; ok {
			list = append(list, m)
		}
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath, data, 0o644)
}

func (s *Store) List(publicOnly bool) []*Monitor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]*Monitor, 0, len(s.order))
	for _, id := range s.order {
		m := s.monitors[id]
		if publicOnly && !m.Public {
			continue
		}
		copyM := *m
		copyM.Heartbeats = append([]Heartbeat(nil), m.Heartbeats...)
		res = append(res, &copyM)
	}
	return res
}

func (s *Store) Add(name, monType, url string, intervalSec int, webhookURL string, public bool) (*Monitor, error) {
	if intervalSec < 10 {
		intervalSec = 10
	}
	if monType != "tcp" {
		monType = "http"
	}
	id := fmt.Sprintf("mon_%d", time.Now().UnixNano())
	m := &Monitor{
		ID:          id,
		Name:        name,
		Type:        monType,
		URL:         url,
		IntervalSec: intervalSec,
		WebhookURL:  webhookURL,
		Active:      true,
		Public:      public,
		Up:          true,
		Heartbeats:  []Heartbeat{},
	}
	s.mu.Lock()
	s.monitors[id] = m
	s.order = append(s.order, id)
	err := s.saveLocked()
	s.mu.Unlock()
	return m, err
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.monitors[id]; !ok {
		return os.ErrNotExist
	}
	delete(s.monitors, id)
	newOrder := make([]string, 0, len(s.order)-1)
	for _, oid := range s.order {
		if oid != id {
			newOrder = append(newOrder, oid)
		}
	}
	s.order = newOrder
	return s.saveLocked()
}

func (s *Store) ToggleActive(id string) (*Monitor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.monitors[id]
	if !ok {
		return nil, os.ErrNotExist
	}
	m.Active = !m.Active
	err := s.saveLocked()
	copyM := *m
	return &copyM, err
}

func (s *Store) RecordHeartbeat(id string, hb Heartbeat, sslDays *int) (stateChanged bool, webhookURL string, monName string, monURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.monitors[id]
	if !ok {
		return false, "", "", ""
	}
	prevUp := m.Up
	hasHistory := len(m.Heartbeats) > 0

	m.Heartbeats = append(m.Heartbeats, hb)
	if len(m.Heartbeats) > maxHeartbeats {
		m.Heartbeats = m.Heartbeats[len(m.Heartbeats)-maxHeartbeats:]
	}
	m.Up = hb.Up
	m.SSLDaysLeft = sslDays
	now := hb.Timestamp
	m.LastCheckedAt = &now
	m.LastLatencyMs = hb.LatencyMs

	upCount := 0
	for _, h := range m.Heartbeats {
		if h.Up {
			upCount++
		}
	}
	m.UptimePercent = float64(upCount) / float64(len(m.Heartbeats)) * 100.0

	_ = s.saveLocked()
	if hasHistory && prevUp != hb.Up && m.WebhookURL != "" {
		return true, m.WebhookURL, m.Name, m.URL
	}
	return false, "", "", ""
}

func CheckMonitor(monType, target string) (Heartbeat, *int) {
	if monType == "tcp" {
		return checkTCP(target), nil
	}
	return checkHTTP(target)
}

func checkTCP(addr string) Heartbeat {
	addr = strings.TrimPrefix(addr, "tcp://")
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	latency := time.Since(start).Milliseconds()

	hb := Heartbeat{
		Timestamp: time.Now(),
		LatencyMs: latency,
	}
	if err != nil {
		hb.Up = false
		hb.Message = err.Error()
		return hb
	}
	conn.Close()
	hb.Up = true
	return hb
}

func checkHTTP(url string) (Heartbeat, *int) {
	client := &http.Client{Timeout: 10 * time.Second}
	start := time.Now()
	resp, err := client.Get(url)
	latency := time.Since(start).Milliseconds()

	hb := Heartbeat{
		Timestamp: time.Now(),
		LatencyMs: latency,
	}
	if err != nil {
		hb.Up = false
		hb.Message = err.Error()
		return hb, nil
	}
	defer resp.Body.Close()

	var sslDays *int
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		days := int(time.Until(resp.TLS.PeerCertificates[0].NotAfter).Hours() / 24)
		sslDays = &days
	}

	hb.StatusCode = resp.StatusCode
	hb.Up = resp.StatusCode >= 200 && resp.StatusCode < 400
	if !hb.Up {
		hb.Message = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	return hb, sslDays
}

func SendWebhook(webhookURL, name, targetURL string, up bool, msg string) {
	status := "DOWN"
	if up {
		status = "UP"
	}
	text := fmt.Sprintf("[PicoBeacon] %s (%s) is %s", name, targetURL, status)
	if msg != "" && !up {
		text += fmt.Sprintf(" - %s", msg)
	}
	payload, _ := json.Marshal(map[string]string{
		"content": text,
		"text":    text,
	})
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(webhookURL, "application/json", bytes.NewReader(payload))
	if err == nil {
		resp.Body.Close()
	}
}
