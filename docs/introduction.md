---
title: Introduction
weight: 1
---

Using this package you can monitor the health of your application by registering one of [the available checks](available-checks/overview.md).

Here's an example where we'll monitor used disk space.

```go
health.New(func(cfg *health.Config) {
    cfg.Checks = []health.Registration{
        health.Register("UsedDiskSpace", health.UsedDiskSpaceCheck{
            WarnAbove: 70,
            FailAbove: 90,
        }),
    }
})
```

When used disk space is over 70%, the result is a warning. Above 90%, it fails. Configure [mail, Slack or Teams](configuring-notifications/general.md) to receive notifications. You can also let Oh Dear monitor the results.

Need a custom check? You [can create your own](basic-usage/creating-custom-checks.md). The package can also display [an overview](viewing-results/on-a-webpage.md) of all health check results.

Start with [installation and setup](installation-setup.md).

## Differences from PHP

Go checks implement an interface rather than extending a class. Configuration uses typed callbacks instead of published PHP files. `ModelStore[T]`, `JobFactory`, `Notifier` and `PageRenderer` replace the corresponding model, job, notification and view extension points.

The default result store is Laravel's configured cache, not a database. Database history stores a complete run atomically in one row and prunes old rows on save. This schema is not interchangeable with PHP Health's per-check rows. Cache results, heartbeat markers and grace markers have a one-year lifetime. Use a shared cache for multiple processes.

Horizon requires an application adapter. PHP's cached config, routes and events have no direct equivalent in a compiled Go app, so the optimization check accepts a deployment verifier. Third-party PHP checks, including Composer security advisories, cannot run in Go.

The dashboard follows the system light or dark preference. Replace its renderer for an application theme. Probe errors become crashed results and are reported through Laravel. Panics are not recovered. Cancellation stops the run without storing partial results. Store, event and delivery errors propagate to the caller.
