---
title: Database connection count
weight: 5
---

This check monitors the server's active database connection count. It supports MySQL, MariaDB and PostgreSQL. The database account must be allowed to inspect server activity.

```go
warn := 40.0
health.Register("Connections", health.DatabaseConnectionCountCheck{
    WarnAbove: &warn,
    FailAbove: 50,
})
```

The default failure threshold is 50. Equality is healthy. Set `Connection` to use a named database connection. SQLite is not supported by this diagnostic.
