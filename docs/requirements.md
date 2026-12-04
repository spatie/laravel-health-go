---
title: Requirements
weight: 3
---

This package requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.2.0` or newer.

Database connectivity supports Laravel's configured drivers. Database size, table size and server connection count diagnostics require MySQL, MariaDB or PostgreSQL. They return errors on unsupported drivers rather than reporting a false healthy status.

Disk usage uses native platform APIs through gopsutil. CPU load averages require an operating system that provides them and are unavailable on Windows. Remote checks require network access to the service. No PHP runtime is used.
