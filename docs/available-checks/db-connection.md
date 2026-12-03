---
title: DB connection
weight: 6
---

This check makes sure your application can connect to a database. If the default database connection does not work, this check will fail.

## Usage

Here's how you can register the check.

```go
func databaseCheck() health.Registration {
	return health.Register("Database", health.DatabaseCheck{})
}
```

### Specifying the database connection

To check another database connection, set `Connection` to its name in Laravel's database configuration.
