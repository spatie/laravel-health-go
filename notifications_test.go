package health_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	health "github.com/spatie/laravel-health-go"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
)

type notifier struct {
	sent [][]health.Result
	err  error
}

func (*notifier) ID() string { return "custom-ops" }
func (n *notifier) Send(ctx context.Context, results []health.Result) error {
	n.sent = append(n.sent, results)
	return n.err
}

func TestCustomNotificationsThrottleFilterAndRetryFailures(t *testing.T) {
	n := &notifier{}
	client := newApp(t, func(c *health.Config) {
		c.OnlyOnFailure = true
		c.Notifications = []health.Notifier{n}
		for _, status := range []health.Status{health.Warning, health.Failed, health.OK} {
			c.Checks = append(c.Checks, health.Register(string(status), health.CheckFunc(func(context.Context) (health.Result, error) {
				return health.Result{Status: status, NotificationMessage: "message"}, nil
			})))
		}
	})
	client.Freeze()
	run(t, client)
	run(t, client)
	if len(n.sent) != 1 || len(n.sent[0]) != 1 || n.sent[0][0].Status != health.Failed {
		t.Fatalf("notifications = %+v", n.sent)
	}
	client.Travel(time.Hour)
	n.err = errors.New("delivery failed")
	_, err := health.From(client.Context()).Run(client.Context(), health.RunOptions{})
	if !errors.Is(err, n.err) {
		t.Fatalf("error = %v", err)
	}
	n.err = nil
	run(t, client)
	if len(n.sent) != 3 {
		t.Fatal("failed send consumed throttle window")
	}
}

func TestBuiltInNotificationsDeliverSelectedResults(t *testing.T) {
	for _, channel := range []string{"slack", "teams"} {
		t.Run(channel, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				var payload map[string]any
				if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&payload) != nil {
					t.Error("webhook must deliver a JSON POST")
				}
				attachments, ok := payload["attachments"].([]any)
				if !ok || len(attachments) != 1 {
					t.Fatalf("webhook payload = %+v", payload)
				}
				attachment := attachments[0].(map[string]any)
				if channel == "slack" && (attachment["title"] != "Database" || attachment["text"] != "Connection failed") {
					t.Error("Slack lost result content")
				}
				if channel == "teams" && attachment["contentType"] != "application/vnd.microsoft.card.adaptive" {
					t.Error("Teams must receive an Adaptive Card")
				}
				w.WriteHeader(200)
			}))
			defer server.Close()
			client := newApp(t, func(c *health.Config) {
				c.Notifications = []health.Notifier{
					health.MailNotifier{To: mail.Address{Email: "ops@example.com"}},
					health.WebhookNotifier{Channel: channel, URL: server.URL},
				}
				c.Checks = []health.Registration{health.Register("Database", health.CheckFunc(func(context.Context) (health.Result, error) {
					return health.Result{Status: health.Failed, NotificationMessage: "Connection failed"}, nil
				}))}
			})
			sent := mailtest.New(client)
			run(t, client)
			run(t, client)
			emails := sent.Emails()
			if requests != 1 || len(emails) != 1 || !emails[0].HasTo("ops@example.com") || !strings.Contains(emails[0].Text, "Database: failed\nConnection failed") {
				t.Fatalf("delivery = %d requests, %+v emails", requests, emails)
			}
		})
	}
}
