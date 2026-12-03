---
title: Redis memory usage
weight: 18
---

This check makes sure Redis is not consuming too much memory. It fails when memory usage reaches the configured maximum.

## Usage

Here's how you can register the check.

```go
func redisMemoryCheck() health.Registration {
	return health.Register("RedisMemory", health.RedisMemoryUsageCheck{
		Connection:  "default",
		WarnAboveMB: 400,
		FailAboveMB: 500,
	})
}
```

The default failure limit is 500 MB, with no warning limit. The Redis user needs permission to run `INFO`.

### Using a different connection

To customize the monitored Redis connection, set `Connection` to its configured name.
