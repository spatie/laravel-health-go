---
title: Flare error count
weight: 9
---

This check monitors how many error occurrences Flare recorded for a project.

```go
health.Register("FlareErrors", health.FlareErrorOccurrenceCountCheck{
    ProjectID: projectID,
    APIToken: token,
    Period: time.Hour,
    WarnAbove: 500,
    FailAbove: 1000,
})
```

Defaults are the preceding hour, warning above 500 and failure above 1000. Equality does not cross a threshold. The token and project ID are required. `BaseURL` can select a test server. API errors or a response without a count return errors, not zero errors.
