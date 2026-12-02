---
title: Installation & setup
weight: 4
---

You can install the package with Go:

```sh
go get github.com/spatie/laravel-health-go@v0.1.0
```

Add the package explicitly in `bootstrap/app.go`. Installing the module alone does not activate it.

```go
import (
    health "github.com/spatie/laravel-health-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{
            health.New(func(cfg *health.Config) {
                cfg.Checks = []health.Registration{
                    health.Register("UsedDiskSpace", health.UsedDiskSpaceCheck{}),
                    health.Register("Database", health.DatabaseCheck{}),
                }
            }),
        },
    }
}
```

## Configuration

Callbacks passed to `New` run after environment defaults. Every application gets a fresh runner. Create mutable stores and probes inside the callback if they must not be shared between applications.

| Environment variable | Default |
| --- | --- |
| `HEALTH_NOTIFICATIONS_ENABLED` | `true` |
| `HEALTH_ONLY_ON_FAILURE` | `false` |
| `HEALTH_NOTIFICATION_THROTTLE_MINUTES` | `60` |
| `HEALTH_SECRET_TOKEN` | Empty |
| `HEALTH_JSON_FAILURE_STATUS` | `200` |
| `HEALTH_TREAT_SKIPPED_AS_FAILURE` | `true` |
| `HEALTH_FRESH_RESULTS` | `true` |
| `OH_DEAR_HEALTH_CHECK_SECRET` | Empty |

Invalid typed environment values stop startup. Routes are opt-in. Protect detailed results with a secret or your application's authorization middleware.

## Migrating the database

No migration is needed for the default cache store. For database history, set `cfg.Stores = []health.ResultStore{health.DatabaseStore("")}` and add this application migration:

```go
db.Migration{
    Name: "2026_12_02_000001_create_health_history",
    Run: health.CreateHistoryTable,
}
```

Register your database driver and run `laravel migrate`. For a custom model, supply its own migration and `ModelStore[T]` adapter.

## Running the checks by scheduling a command

Schedule a call every minute in the application's `Options.Schedule`:

```go
func(ctx context.Context, s *schedule.Schedule) {
    s.Call("health-check", func(ctx context.Context) error {
        _, err := health.From(ctx).Run(ctx, health.RunOptions{})
        return err
    }).EveryMinute()
}
```

Run `laravel schedule:work` under your process supervisor. Use a shared cache such as Redis or the database for heartbeat jobs and scheduled commands running in separate processes. Laravel's memory cache is process-local.

## Running checks by sending HTTP requests

Register [HTTP endpoints](basic-usage/endpoints.md). They run fresh checks by default. Set `FreshResults = false` to serve stored results, with `?fresh` available to explicitly request a run.
