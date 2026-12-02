---
title: Redis memory usage
weight: 8
---

This check monitors Redis memory usage through `INFO memory`.

```go
health.Register("RedisMemory", health.RedisMemoryUsageCheck{
    Connection: "default",
    WarnAboveMB: 400,
    FailAboveMB: 500,
})
```

Memory is `used_memory` divided by 1024 × 1024 and rounded to two decimals. The default failure limit is 500 MB, with no warning limit. Equality with a configured limit crosses it. The Redis user needs permission to run INFO. Missing or malformed memory data returns an error instead of reporting zero usage.
