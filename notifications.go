package health

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"
	"go.laravel.com/mail"
)

// Notifier replaces both notification formatting and recipient selection.
// ID identifies an independently throttled delivery channel and recipient.
type Notifier interface {
	ID() string
	Send(context.Context, []Result) error
}

func (h *Runner) notify(ctx context.Context, snapshot Snapshot) error {
	if !h.config.NotificationsEnabled {
		return nil
	}
	results := []Result{}
	for _, r := range snapshot.CheckResults {
		if r.NotificationMessage != "" && (!h.config.OnlyOnFailure || r.Status == Failed) {
			results = append(results, r)
		}
	}
	if len(results) == 0 {
		return nil
	}
	for _, channel := range h.config.Notifications {
		key := "health:notification:" + channel.ID()
		if h.config.NotificationThrottle > 0 {
			claimed, err := cache.Add(ctx, key, true, h.config.NotificationThrottle)
			if err != nil {
				return err
			}
			if !claimed {
				continue
			}
		}
		if err := channel.Send(ctx, results); err != nil {
			if h.config.NotificationThrottle > 0 {
				if cleanup := cache.Forget(ctx, key); cleanup != nil {
					return fmt.Errorf("health: notification: %w, throttle cleanup: %v", err, cleanup)
				}
			}
			return fmt.Errorf("health: notification %s: %w", channel.ID(), err)
		}
	}
	return nil
}

type MailNotifier struct {
	To      mail.Recipient
	From    mail.Address
	Subject string
}

func (n MailNotifier) ID() string { return "mail:" + n.To.MailAddress().Email }
func (n MailNotifier) Send(ctx context.Context, results []Result) error {
	subject := n.Subject
	if subject == "" {
		subject = "Application health checks need attention"
	}
	var body strings.Builder
	for _, r := range results {
		fmt.Fprintf(&body, "%s: %s\n%s\n\n", r.Label, r.Summary(), r.NotificationMessage)
	}
	return mail.To(n.To).Send(ctx, mail.Message{From: n.From, Subject: subject, Text: body.String()})
}

// WebhookNotifier sends Slack attachments or a Microsoft Teams Adaptive Card.
type WebhookNotifier struct{ URL, Channel string }

func (n WebhookNotifier) ID() string {
	return fmt.Sprintf("%s:%x", n.Channel, sha256.Sum256([]byte(n.URL)))
}
func (n WebhookNotifier) Send(ctx context.Context, results []Result) error {
	var payload any
	switch n.Channel {
	case "slack":
		attachments := []map[string]any{}
		for _, r := range results {
			color := "#2EB67D"
			if r.Status == Warning {
				color = "#ECB22E"
			} else if r.Status == Failed || r.Status == Crashed {
				color = "#E01E5A"
			}
			attachments = append(attachments, map[string]any{"title": r.Label, "text": r.NotificationMessage, "color": color})
		}
		payload = map[string]any{"text": "Application health checks need attention", "attachments": attachments}
	case "teams":
		body := []map[string]any{{"type": "TextBlock", "text": "Application health checks need attention", "weight": "Bolder", "wrap": true}}
		for _, r := range results {
			body = append(body, map[string]any{"type": "TextBlock", "text": r.Label + ": " + r.NotificationMessage, "wrap": true})
		}
		payload = map[string]any{"type": "message", "attachments": []any{map[string]any{"contentType": "application/vnd.microsoft.card.adaptive", "content": map[string]any{"$schema": "http://adaptivecards.io/schemas/adaptive-card.json", "type": "AdaptiveCard", "version": "1.4", "body": body}}}}
	default:
		return fmt.Errorf("health: unsupported webhook channel %q", n.Channel)
	}
	_, err := httpclient.Timeout(10*time.Second).EnsureSuccessful().JSON(payload).Post(ctx, n.URL)
	return err
}
