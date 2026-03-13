package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/cassiel99/sitemon/internal/checker"
)

const maxRecords = 10_000

// Record is one persisted check result.
type Record struct {
	URL        string        `json:"url"`
	Name       string        `json:"name"`
	StatusCode int           `json:"status_code"`
	DurationMs int64         `json:"duration_ms"`
	Up         bool          `json:"up"`
	Error      string        `json:"error,omitempty"`
	Timestamp  time.Time     `json:"timestamp"`
}

// Stats aggregates records for a single target.
type Stats struct {
	URL       string
	Name      string
	Total     int
	UpCount   int
	AvgMs     float64
	Uptime    float64
	LastCheck time.Time
	LastUp    bool
}

// Storage persists check results to a JSON file.
type Storage struct {
	path string
	mu   sync.Mutex
}

// New creates or opens a Storage at the given path.
func New(path string) (*Storage, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return &Storage{path: path}, nil
}

// Save appends checker results to the history file.
func (s *Storage) Save(results []checker.Result) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	records, _ := s.load()

	for _, r := range results {
		rec := Record{
			URL:        r.Target.URL,
			Name:       r.Target.Name,
			StatusCode: r.StatusCode,
			DurationMs: r.Duration.Milliseconds(),
			Up:         r.Up,
			Timestamp:  r.Timestamp,
		}
		if r.Error != nil {
			rec.Error = r.Error.Error()
		}
		records = append(records, rec)
	}

	// Trim oldest records to stay within limit.
	if len(records) > maxRecords {
		records = records[len(records)-maxRecords:]
	}

	return s.write(records)
}

// Stats returns aggregated statistics grouped by URL.
func (s *Storage) Stats() ([]Stats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	records, err := s.load()
	if err != nil {
		return nil, err
	}

	type accumulator struct {
		Stats
		totalDurationMs int64
	}

	acc := map[string]*accumulator{}
	// Preserve insertion order for display.
	order := []string{}

	for _, r := range records {
		if _, ok := acc[r.URL]; !ok {
			acc[r.URL] = &accumulator{Stats: Stats{URL: r.URL, Name: r.Name}}
			order = append(order, r.URL)
		}
		a := acc[r.URL]
		a.Total++
		if r.Up {
			a.UpCount++
		}
		a.totalDurationMs += r.DurationMs
		a.LastCheck = r.Timestamp
		a.LastUp = r.Up
	}

	result := make([]Stats, 0, len(acc))
	for _, url := range order {
		a := acc[url]
		if a.Total > 0 {
			a.Uptime = float64(a.UpCount) / float64(a.Total) * 100
			a.AvgMs = float64(a.totalDurationMs) / float64(a.Total)
		}
		result = append(result, a.Stats)
	}
	return result, nil
}

func (s *Storage) load() ([]Record, error) {
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return []Record{}, nil
	}
	if err != nil {
		return nil, err
	}
	var records []Record
	return records, json.Unmarshal(data, &records)
}

func (s *Storage) write(records []Record) error {
	data, err := json.Marshal(records)
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}
