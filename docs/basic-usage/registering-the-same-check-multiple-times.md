---
title: Registering the same check multiple times
weight: 5
---

You might want to register generic checks more than once, such as pinging multiple sites. Each registration must have a unique name.

```go
func configure(cfg *health.Config) {
	cfg.Checks = []health.Registration{
		health.Register("Website", health.PingCheck{URL: "https://example.com"}),
		health.Register("API", health.PingCheck{URL: "https://api.example.com"}),
	}
}
```

Duplicate or empty names stop application startup. Set `Registration.Label` for a different display label. Names also identify fakes and failure grace periods.
