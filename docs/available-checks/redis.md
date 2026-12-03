---
title: Redis
weight: 17
---

This check makes sure Redis is running. By default, it checks the `default` connection.

## Usage

Here's how you can register the check.

```go
func redisCheck() health.Registration {
	return health.Register("Redis", health.RedisCheck{Connection: "default"})
}
```

### Customizing the connection

To customize the monitored Redis connection, set `Connection` to its configured name.
