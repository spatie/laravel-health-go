---
title: Flare error count
weight: 12
---

This check monitors the number of errors and exceptions your application reports to [Flare](https://flareapp.io). You'll need a Flare account.

By default, this check sends:

- a warning when more than 500 errors were reported in the past 60 minutes
- a failure when more than 1000 errors were reported in the past 60 minutes

## Usage

To start using this check, you need a Flare API token and project ID. Check the [Flare docs](https://flareapp.io/docs) for how to get these values.

Here's how you can register the check.

```go
func flareCheck(projectID int64, token string) health.Registration {
	return health.Register("FlareErrors", health.FlareErrorOccurrenceCountCheck{
		ProjectID: projectID,
		APIToken:  token,
	})
}
```

## Customizing the amount of errors

Set `WarnAbove` and `FailAbove` to customize the number of errors that triggers a warning or failure. Set `Period` to change the time period.
