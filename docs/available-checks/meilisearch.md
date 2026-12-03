---
title: Meilisearch
weight: 14
---

This check verifies if Meilisearch is running. It calls Meilisearch's health endpoint and verifies that its status is `available` or `running`.

## Usage

Here's how you can register the check.

```go
func searchCheck() health.Registration {
	return health.Register("Meilisearch", health.MeilisearchCheck{})
}
```

### Customizing the endpoint

By default, the check tries to get a response from `http://127.0.0.1:7700/health`. Set `URL` to change it.

### Customizing the timeout

By default, the check has a timeout of one second. Set `Timeout` to change the maximum request duration.

### Adding an authorization header

Set `Token` to add a bearer authorization header to the request.

```go
func customSearchCheck(token string) health.Registration {
	return health.Register("Meilisearch", health.MeilisearchCheck{
		URL:     "https://search.example.com/health",
		Timeout: 2 * time.Second,
		Token:   token,
	})
}
```
