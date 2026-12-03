---
title: DB connection count
weight: 7
---

This check makes sure your database doesn't have too many active connections. It supports MySQL, MariaDB and PostgreSQL.

If there are more than 50 connections, this check will fail. You can customize that amount.

## Usage

Here's how you can register the check with a warning threshold of 50 and a failure threshold of 100.

```go
func connectionCountCheck() health.Registration {
	warn := 50.0
	return health.Register("Connections", health.DatabaseConnectionCountCheck{
		WarnAbove: &warn,
		FailAbove: 100,
	})
}
```

### Specifying the database connection

To check another database connection, set `Connection` to its configured name. The database account must be allowed to inspect server activity.
