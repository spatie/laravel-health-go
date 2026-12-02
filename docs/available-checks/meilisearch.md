---
title: Meilisearch
weight: 9
---

This check makes sure Meilisearch is running by requesting its health endpoint.

```go
health.Register("Meilisearch", health.MeilisearchCheck{
    URL: "http://search:7700/health",
    Timeout: time.Second,
})
```

By default it uses `http://127.0.0.1:7700/health`. Set `Token` if your deployment requires a bearer token. The endpoint must return a successful HTTP status and JSON with status `available` or `running`. A reachable server with another response fails the check.
