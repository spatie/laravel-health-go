---
title: Via mail
weight: 2
---

When a check starts returning warnings or failures, you can get notified via mail. Configure a mail driver in your application, then add a `MailNotifier` in your health configuration callback.

```go
func configure(cfg *health.Config) {
	cfg.Notifications = []health.Notifier{
		health.MailNotifier{
			To:      mail.Address{Email: "ops@example.com"},
			Subject: "Application health checks need attention",
		},
	}
}
```

Import `go.laravel.com/mail`. Set `From` to override the sender. For a custom template or recipient lookup, implement `health.Notifier`.
