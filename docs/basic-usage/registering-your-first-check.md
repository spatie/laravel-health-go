---
title: Registering your first check
weight: 1
---

This package offers various checks to monitor different aspects of your application. Register the checks you want to run in `Config.Checks`.

```go
health.New(func(cfg *health.Config) {
    cfg.Checks = []health.Registration{
        health.Register("UsedDiskSpace", health.UsedDiskSpaceCheck{}),
        health.Register("Database", health.DatabaseCheck{}),
    }
})
```

All registered checks run when `health:check` executes. Follow the installation instructions to schedule a run every minute. Results with nonempty notification messages are eligible for configured notification channels.

## Frequency

Checks run on every invocation by default. Set a five-field cron expression and optional IANA timezone to restrict when a check is due.

```go
health.Registration{
    Name: "NightlyDisk",
    Check: health.UsedDiskSpaceCheck{},
    Cron: "0 2 * * *",
    Timezone: "Europe/Brussels",
}
```

The default timezone is UTC. Schedules match the current minute, including when invoked partway through it. Calling twice in that minute runs a due check twice. The runner does not start its own scheduler.
