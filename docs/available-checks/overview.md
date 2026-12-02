---
title: Overview
weight: 1
---

The following checks are available out of the box. Register each with a unique name using `health.Register`.

- [Backups](backups.md)
- [Cache](cache.md)
- [Cached config, routes and events](cached-config-routes-and-events.md), through a Go deployment adapter
- [CPU load](cpu-load.md)
- [Database connection count](db-connection-count.md)
- [Database connection](db-connection.md)
- [Database size](db-size-check.md)
- [Database table size](db-table-size-check.md)
- [Debug mode](debug-mode.md)
- [Environment](environment.md)
- [Flare error count](flare-error-count.md)
- [Horizon](horizon.md), through a supervisor adapter
- [Meilisearch](meilisearch.md)
- [Ping](ping.md)
- [Queue](queue.md)
- [Redis memory usage](redis-memory-usage.md)
- [Redis](redis.md)
- [Reverb](reverb.md)
- [Schedule](schedule.md)
- [Used disk space](used-disk-space.md)

The optional PHP [security advisories](security-advisories.md) check is not included. You can [create a custom check](../basic-usage/creating-custom-checks.md) for application-specific dependencies.
