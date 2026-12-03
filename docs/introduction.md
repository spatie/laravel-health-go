---
title: Introduction
weight: 1
---

Using this package you can monitor the health of your application by registering one of [the available checks](available-checks/overview.md).

Here's an example where we'll monitor used disk space.

```go
func configure(cfg *health.Config) {
	cfg.Checks = []health.Registration{
		health.Register("UsedDiskSpace", health.UsedDiskSpaceCheck{
			WarnAbove: 70,
			FailAbove: 90,
		}),
	}
}
```

When the used disk space is over 70%, a notification with a warning will be sent. If it's above 90%, you'll get an error notification. Configure [mail, Slack or Teams](configuring-notifications/general.md) to receive these notifications.

Need a custom check? You [can create your own](basic-usage/creating-custom-checks.md). The package can also display [an overview](viewing-results/on-a-webpage.md) of all health check results.

Start with [installation and setup](installation-setup.md).

## Differences from PHP

Register checks through typed Go configuration instead of a service provider. Results use Laravel's configured cache by default. You can also [keep a history in the database](storing-results/in-the-database.md).

The [Horizon](available-checks/horizon.md) and [cached configuration](available-checks/cached-config-routes-and-events.md) checks need application-specific adapters. Third-party PHP checks cannot run in Go.
