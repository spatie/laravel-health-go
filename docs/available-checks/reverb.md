---
title: Reverb
weight: 9
---

This check verifies connectivity and credentials through Reverb's Pusher-compatible channel listing API.

```go
health.Register("Reverb", health.ReverbCheck{
    URL: "https://reverb.example.com",
    AppID: appID,
    Key: appKey,
    Secret: appSecret,
})
```

Supply credentials from your application's secret configuration. Requests use an HMAC-SHA256 signature and a one-second default timeout. Empty channel lists are healthy. Unauthorized, malformed or unsuccessful responses fail. This checks the HTTP API, not end-to-end WebSocket delivery.
