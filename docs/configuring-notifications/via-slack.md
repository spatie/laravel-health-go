---
title: Via Slack
weight: 3
---

Create a Slack incoming webhook and supply its URL from your application's secrets.

```go
cfg.Notifications = []health.Notifier{
    health.WebhookNotifier{Channel: "slack", URL: slackWebhookURL},
}
```

The message has one attachment per eligible result, with status-specific colors. The webhook selects the Slack destination. Requests have a ten-second timeout and non-successful HTTP responses fail delivery. Do not commit webhook URLs to source control.
