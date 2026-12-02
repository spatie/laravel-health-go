---
title: General
weight: 1
---

Whenever a check returns a notification message, the package can send you a notification. Configure channels in `Config.Notifications`.

Out of the box, notifications can be sent via [mail](via-mail.md), [Slack](via-slack.md) and [Microsoft Teams](via-teams.md). [Oh Dear](via-oh-dear.md) can poll results and manage delivery independently.

## Throttling notifications

Notifications are throttled so you don't get overwhelmed when something goes wrong. By default, each channel and recipient receives at most one notification per hour. Set `Config.NotificationThrottle` to change that duration or zero to disable throttling. Failed delivery clears the throttle claim so the next run can retry.

Throttle keys use Laravel's default cache. Use a shared cache for multiple processes. A channel's ID must be unique for each recipient and delivery destination.

## Only notify on failures

Set `Config.OnlyOnFailure = true` to send only `Failed` results. It excludes warnings, crashes and other statuses. By default any result with a nonempty message is eligible. Set `NotificationsEnabled = false` to disable all package deliveries.

## Custom notifications and recipients

Implement `health.Notifier` to replace formatting, recipient resolution or transport. `ID() string` identifies the independently throttled destination. `Send(context.Context, []health.Result) error` receives the selected results. Resolve your application user model or tenant recipients there. No built-in notifiable model is imposed.
