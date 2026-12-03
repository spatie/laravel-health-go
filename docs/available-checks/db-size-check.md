---
title: DB size
weight: 8
---

This check makes sure your database is not too big. It supports MySQL, MariaDB and PostgreSQL.

The check fails when the database reaches the configured maximum size.

## Usage

Here's how you can register the check.

```go
func databaseSizeCheck() health.Registration {
	return health.Register("DatabaseSize", health.DatabaseSizeCheck{FailAboveGB: 5})
}
```

The default limit is 1 GB.

### Specifying the database connection

To check another database connection, set `Connection` to its configured name.
