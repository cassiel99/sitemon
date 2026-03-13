package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/cassiel99/sitemon/internal/checker"
)

// Notifier sends alerts when a target goes down.
type Notifier struct {
	slackWebhook string
}

// New creates a Notifier. If slackWebhook is empty, notifications are silently skipped.
func New(slackWebhook string) *Notifier {
	return &Notifier{slackWebhook: slackWebhook}
}

// Notify sends an alert for every DOWN result.
func (n *Notifier) Notify(results []checker.Result) {
	if n.slackWebhook == "" {
		return
	}
	for _, r := range results {
		if !r.Up {
			name := r.Target.Name
			if name == "" {
				name = r.Target.URL
			}
			msg := fmt.Sprintf(":red_circle: *%s* is DOWN\nURL: %s", name, r.Target.URL)
			if r.Error != nil {
				msg += fmt.Sprintf("\nError: %v", r.Error)
			} else {
				msg += fmt.Sprintf("\nStatus: %d", r.StatusCode)
			}
			n.sendSlack(msg)
		}
	}
}

type slackPayload struct {
	Text string `json:"text"`
}

func (n *Notifier) sendSlack(msg string) {
	payload := slackPayload{Text: msg}
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	resp, err := http.Post(n.slackWebhook, "application/json", bytes.NewReader(data)) //nolint:noctx
	if err != nil {
		return
	}
	defer resp.Body.Close()
}
