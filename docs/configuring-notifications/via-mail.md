---
title: Via mail
weight: 2
---

You can send health notifications through Laravel's mail service.

```go
cfg.Notifications = []health.Notifier{
    health.MailNotifier{
        To: mail.Address{Email: "ops@example.com"},
        Subject: "Application health checks need attention",
    },
}
```

Import `go.laravel.com/mail`. Configure a mail driver in the host app. Set `From` to override the sender. Messages contain each result's label, summary and notification message. Delivery errors propagate to the runner. For a custom template or model-based recipient lookup, implement `Notifier`.
