---
title: Reverb
weight: 18
---

This check makes sure your application can communicate with your [Laravel Reverb](https://reverb.laravel.com) server.

It sends a signed, read-only request to Reverb's channels endpoint. No event is broadcast.

## Usage

Here's how you can register the check. Supply the server URL and credentials from your application's configuration.

```go
func reverbCheck(url, appID, key, secret string) health.Registration {
	return health.Register("Reverb", health.ReverbCheck{
		URL:    url,
		AppID:  appID,
		Key:    key,
		Secret: secret,
	})
}
```

The check fails when required settings are missing, the server cannot be reached, the credentials are rejected or the response is not a valid channel listing.

### Customizing the timeout

By default, the check has a timeout of one second. Set `Timeout` to change the maximum request duration.

### What this check does not verify

This is not a WebSocket handshake or subscription check. Reverb's HTTP API does not independently validate the app key. It also does not verify that browsers can reach your public WebSocket host. Use an external uptime monitor for that.
