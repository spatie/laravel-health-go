---
title: Ping
weight: 15
---

This check sends a request to a given URL. It reports a failure when that URL doesn't respond with a successful response code within a second.

## Usage

Here's how you can register the check.

```go
func websiteCheck() health.Registration {
	return health.Register("Website", health.PingCheck{URL: "https://example.com"})
}
```

### Customizing the timeout

Set `Timeout` to the maximum time the HTTP request should run before the check fails. Go durations also support milliseconds.

```go
func websiteCheckWithTimeout() health.Registration {
	return health.Register("Website", health.PingCheck{
		URL:     "https://example.com",
		Timeout: 500 * time.Millisecond,
	})
}
```

### Customizing the name

Give each registration a different name when monitoring multiple sites.

```go
func websiteChecks() []health.Registration {
	return []health.Registration{
		health.Register("Example", health.PingCheck{URL: "https://example.com"}),
		health.Register("Spatie", health.PingCheck{URL: "https://spatie.be"}),
	}
}
```

### Customizing the retry times

Set `Attempts` to the total number of attempts before failing. The default is one attempt.

```go
func websiteCheckWithRetries() health.Registration {
	return health.Register("Website", health.PingCheck{
		URL:      "https://example.com",
		Attempts: 3,
	})
}
```

### Fail after minutes

By default, the check immediately reports a failure when the URL is unreachable. Set `FailAfter` on its registration to report a warning first. If the URL remains unreachable for that duration, the result becomes failed.

```go
func websiteCheckWithGrace() health.Registration {
	return health.Registration{
		Name:       "Website",
		Check:      health.PingCheck{URL: "https://example.com"},
		FailAfter:  5 * time.Minute,
		CacheStore: "redis",
	}
}
```

### Customize the cache store

The failure grace period relies on cache. Set `Registration.CacheStore` to a shared cache store when checks run in separate processes. Each registration name gets its own failure timestamp.
