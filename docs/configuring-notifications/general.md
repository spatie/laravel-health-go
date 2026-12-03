---
title: General
weight: 1
---

Whenever a check returns a notification message, the package can send you a notification. Configure channels in `Config.Notifications`.

Out of the box, notifications can be sent:

- via [mail](via-mail.md)
- via [Slack](via-slack.md)
- via [Microsoft Teams](via-teams.md)
- via [Oh Dear](via-oh-dear.md), which can monitor results and send notifications even when your application is down

## Throttling notifications

Notifications are throttled so you don't get overwhelmed when something goes wrong. By default, each channel and recipient receives at most one notification per hour. Set `Config.NotificationThrottle` to change that duration or zero to disable throttling. Failed delivery clears the throttle claim so the next run can retry.

Use a shared cache to throttle notifications across multiple processes.

## Only notify on failures

By default, any result with a notification message is eligible. To receive only results with a `Failed` status, set `OnlyOnFailure` in your configuration callback.

```go
func configure(cfg *health.Config) {
	cfg.OnlyOnFailure = true
}
```

## Custom notifications and recipients

Implement `health.Notifier` to replace formatting, recipient resolution or transport. `ID() string` identifies the independently throttled destination. `Send(context.Context, []health.Result) error` receives the selected results. Resolve your application user model or tenant recipients there. No built-in notifiable model is imposed.
