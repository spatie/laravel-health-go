---
title: Via Slack
weight: 2
---

When a check starts returning warnings or failures, you can get notified via Slack. No extra package is needed.

Create an incoming webhook using the [Slack API docs](https://api.slack.com/messaging/webhooks), then pass its URL to your configuration callback.

```go
func configure(cfg *health.Config, slackWebhookURL string) {
	cfg.Notifications = []health.Notifier{
		health.WebhookNotifier{Channel: "slack", URL: slackWebhookURL},
	}
}
```

The webhook selects the Slack destination. Keep its URL in your application's secrets, not in source control.
