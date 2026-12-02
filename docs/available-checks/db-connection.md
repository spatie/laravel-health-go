---
title: Database connection
weight: 5
---

This check makes sure your application can connect to the database by executing `SELECT 1`.

```go
health.Register("Database", health.DatabaseCheck{})
```

## Customizing the connection

Set `Connection` to a named connection in Laravel's database configuration. An empty connection uses the application's default. Register the relevant database driver in your host application.
