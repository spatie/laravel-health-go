---
title: Ping
weight: 7
---

This check makes sure a URL responds successfully. It sends an HTTP request, not an ICMP ping.

```go
health.Register("Website", health.PingCheck{
    URL: "https://example.com",
    Timeout: 2*time.Second,
    Attempts: 3,
    Headers: map[string]string{"X-Probe": "health"},
})
```

The defaults are GET, one second and one attempt. Any 2xx response succeeds. Set `Method` for HEAD or another HTTP method. `Attempts` is the total number of attempts, not retries after an initial request. Set `FailureMessage` to customize the alert. Cancellation propagates to the runner.
