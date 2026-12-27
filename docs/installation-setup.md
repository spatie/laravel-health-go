---
title: Installation & setup
weight: 4
---

## Upgrading to v0.1.5

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

You can install the package with Go:

```sh
go get github.com/spatie/laravel-health-go@v0.1.5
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

## Publishing the config file

There is no config file to publish. Use the callback passed to `health.New` to change the configuration. It runs after these environment settings have been read.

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

Protect detailed result routes with a secret or your application's authorization middleware.

## Migrating the database

No migration is needed for the default cache store. For database history, set `cfg.Stores = []health.ResultStore{health.DatabaseStore("")}` and add this application migration:

```go
func migrations() []db.Migration {
	return []db.Migration{{
		Name: "2026_12_02_000001_create_health_history",
		Run:  health.CreateHistoryTable,
	}}
}
```

Register your database driver and run `go run . migrate`. For a custom model, supply its own migration and `ModelStore[T]` adapter.

## Running the checks by scheduling a command

Schedule a call every minute in the application's `Options.Schedule`:

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("health-check", func(ctx context.Context) error {
		_, err := health.From(ctx).Run(ctx, health.RunOptions{})
		return err
	}).EveryMinute()
}
```

Run `go run . schedule:work` under your process supervisor. Use a shared cache such as Redis or the database when checks and heartbeats run in separate processes.

## Running checks by sending HTTP requests

Register [HTTP endpoints](basic-usage/endpoints.md). They run fresh checks by default. Set `FreshResults = false` to serve stored results, with `?fresh` available to explicitly request a run.
