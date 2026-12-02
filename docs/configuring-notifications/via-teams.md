---
title: Via Microsoft Teams
weight: 4
---

Configure a Teams endpoint that accepts Adaptive Card webhook messages and pass its URL from application secrets.

```go
cfg.Notifications = []health.Notifier{
    health.WebhookNotifier{Channel: "teams", URL: teamsWebhookURL},
}
```

The package sends an Adaptive Card 1.4 containing the result labels and messages. Requests have a ten-second timeout. Non-successful HTTP responses fail delivery and release the throttle claim for retry.
