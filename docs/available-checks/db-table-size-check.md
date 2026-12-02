---
title: Database table size
weight: 5
---

This check monitors the size of individual MySQL, MariaDB or PostgreSQL tables.

```go
health.Register("TableSizes", health.DatabaseTableSizeCheck{
    Tables: map[string]float64{
        "users": 100,
        "events": 500,
    },
})
```

Limits are in MB, calculated as bytes divided by 1024 × 1024. A table fails only when it exceeds its limit. Set `Connection` for another configured connection. Metadata includes actual and maximum sizes for each table. Table names are query parameters, not interpolated SQL.
