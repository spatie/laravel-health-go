---
title: As JSON
weight: 2
---

When using `JSONFileStore`, the latest check results are written to a JSON file.

Configure the store in `Config.Stores`:

```go
func configureJSONStore(cfg *health.Config) {
	cfg.Stores = []health.ResultStore{
		health.JSONFileStore{Disk: "s3", Path: "health.json"},
	}
}
```

`Disk` can be any disk configured in your application. Using an external disk such as S3 lets you read the latest results even when your application goes down. An external monitor should notice that `finishedAt` stops updating.

The JSON has two top-level properties:

- `finishedAt` is the Unix timestamp when the checks finished
- `checkResults` contains the results of all checks

You can parse the file to build a dashboard or let an external service monitor it.
