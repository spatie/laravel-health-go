---
title: Database size
weight: 5
---

This check monitors the size of a MySQL, MariaDB or PostgreSQL database.

```go
health.Register("DatabaseSize", health.DatabaseSizeCheck{FailAboveGB: 5})
```

The default limit is 1 GB. As in the PHP package, size is bytes divided by 1024 × 1024 × 1000 and rounded to two decimals. A size equal to the limit fails. Set `Connection` for a named database connection. SQLite is not supported.
