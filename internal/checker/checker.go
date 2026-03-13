package checker

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/cassiel99/sitemon/internal/config"
)

// Result holds the outcome of a single availability check.
type Result struct {
	Target     config.Target
	StatusCode int
	Duration   time.Duration
	Error      error
	Timestamp  time.Time
	Up         bool
}

// Checker performs HTTP checks against targets.
type Checker struct {
	client *http.Client
}

// New creates a Checker with the given request timeout.
func New(timeout time.Duration) *Checker {
	return &Checker{
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
	}
}

// Check performs a single GET request against the target.
func (c *Checker) Check(ctx context.Context, target config.Target) Result {
	result := Result{
		Target:    target,
		Timestamp: time.Now(),
	}

	expectedStatus := target.ExpectedStatus
	if expectedStatus == 0 {
		expectedStatus = http.StatusOK
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.URL, nil)
	if err != nil {
		result.Error = fmt.Errorf("creating request: %w", err)
		return result
	}
	req.Header.Set("User-Agent", "sitemon/1.0")

	start := time.Now()
	resp, err := c.client.Do(req)
	result.Duration = time.Since(start)

	if err != nil {
		result.Error = err
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	result.Up = resp.StatusCode == expectedStatus
	return result
}

// CheckAll checks all targets concurrently and returns results in the original order.
func (c *Checker) CheckAll(ctx context.Context, targets []config.Target) []Result {
	type indexed struct {
		idx    int
		result Result
	}

	ch := make(chan indexed, len(targets))
	for i, target := range targets {
		go func(idx int, t config.Target) {
			ch <- indexed{idx, c.Check(ctx, t)}
		}(i, target)
	}

	results := make([]Result, len(targets))
	for range targets {
		item := <-ch
		results[item.idx] = item.result
	}
	return results
}
