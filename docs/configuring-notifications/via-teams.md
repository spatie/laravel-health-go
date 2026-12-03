---
title: Via Microsoft Teams
weight: 4
---

When a check starts returning warnings or failures, you can get notified in a Microsoft Teams channel. No extra package is needed.

In your Teams channel, open **Workflows** and pick **"Send webhook alerts to a channel"**. Its trigger is "When a Teams webhook request is received". Save the workflow and copy its webhook URL.

Set the trigger's authentication type to **Anyone**. This channel sends requests without a Microsoft Entra token. Treat the webhook URL as a secret.

Pass the URL to your health configuration callback.

```go
func configure(cfg *health.Config, teamsWebhookURL string) {
	cfg.Notifications = []health.Notifier{
		health.WebhookNotifier{Channel: "teams", URL: teamsWebhookURL},
	}
}
```

The notification is posted as an [Adaptive Card](https://adaptivecards.io). It lists each eligible check and its message.
