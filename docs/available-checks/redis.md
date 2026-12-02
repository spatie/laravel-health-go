---
title: Redis
weight: 8
---

This check makes sure the application can connect to Redis by sending PING.

```go
health.Register("Redis", health.RedisCheck{Connection: "default"})
```

`Connection` names a connection registered in the host's Redis configuration. Its default is `default`. Connection and ping failures produce failed results.
