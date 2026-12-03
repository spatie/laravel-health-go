---
title: DB table size
weight: 9
---

This check makes sure the tables of your database are not too big. It supports MySQL, MariaDB and PostgreSQL.

If one of the given tables is bigger than its specified maximum, the check will fail.

## Usage

Here's how you can register the check. Limits are in MB.

```go
func tableSizeCheck() health.Registration {
	return health.Register("TableSizes", health.DatabaseTableSizeCheck{
		Tables: map[string]float64{
			"users":  100,
			"events": 500,
		},
	})
}
```

### Specifying the database connection

To check another database connection, set `Connection` to its configured name.
