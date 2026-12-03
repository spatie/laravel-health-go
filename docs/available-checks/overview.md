---
title: Overview
weight: 1
---

Using this package you can register one or more checks to verify the health of your application.

These are the checks created by us:

- [Application Cache](cache.md)
- [Backups](backups.md)
- [Cached config, routes and events](cached-config-routes-and-events.md), through a Go deployment adapter
- [CPU load](cpu-load.md)
- [Database connection](db-connection.md)
- [Database connection count](db-connection-count.md)
- [Database size](db-size-check.md)
- [Database table size](db-table-size-check.md)
- [Debug mode](debug-mode.md)
- [Environment](environment.md)
- [Flare error count](flare-error-count.md)
- [Horizon](horizon.md), through a supervisor adapter
- [Meilisearch](meilisearch.md)
- [Ping](ping.md)
- [Queue](queue.md)
- [Redis](redis.md)
- [Redis memory usage](redis-memory-usage.md)
- [Reverb](reverb.md)
- [Schedule](schedule.md)
- [Used disk space](used-disk-space.md)

The optional PHP [security advisories](security-advisories.md) check is not included. You can [create a custom check](../basic-usage/creating-custom-checks.md) for application-specific dependencies.

## Third party checks

If you have created a custom check, consider packaging it so others can use it too. PHP health-check packages cannot be installed in Go applications.
