---
title: Registering your first check
weight: 1
---

This package offers [various checks](../available-checks/overview.md) to monitor different aspects of your application.

You can register the checks you want to run in `Config.Checks`. Here's an example where we're going to register `UsedDiskSpaceCheck` and `DatabaseCheck`. Typically, you would put this configuration in `bootstrap/app.go`.

```go
func configure(cfg *health.Config) {
	cfg.Checks = []health.Registration{
		health.Register("UsedDiskSpace", health.UsedDiskSpaceCheck{}),
		health.Register("Database", health.DatabaseCheck{}),
	}
}
```

Pass this function to `health.New` in your application's `Packages` list.

All registered checks run when `health:check` executes. If you followed [the installation instructions](../installation-setup.md), you have already scheduled that command to execute every minute.

If you haven't scheduled that command, you can run the checks and view the results [via HTTP](../viewing-results/on-a-webpage.md) or [JSON](../viewing-results/as-json.md).

When a check returns a warning or failure message, a notification can be sent. You can learn more in [the section on configuring notifications](../configuring-notifications/general.md).

You can also keep a history of [the results in your own database](../storing-results/in-the-database.md).

## Frequency

You can configure how often checks should run. By default, checks run on every invocation. Set `Cron` to a five-field cron expression to change this. You can also choose the timezone. The default timezone is UTC.

```go
func nightlyDiskCheck() health.Registration {
	return health.Registration{
		Name:     "NightlyDisk",
		Check:    health.UsedDiskSpaceCheck{},
		Cron:     "0 2 * * *",
		Timezone: "Europe/Brussels",
	}
}
```

This check will run at 2 AM Brussels time when the scheduled `health:check` command executes.
