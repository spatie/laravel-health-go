---
title: Via Oh Dear
weight: 5
---

Your application can be in such a bad state that it can't send notifications anymore. A possible solution is to let [Oh Dear](https://ohdear.app) monitor your checks and send notifications for you.

Using Oh Dear also lets you snooze notifications and use delivery channels such as Telegram, Discord, Microsoft Teams and webhooks.

This package can register a protected endpoint where Oh Dear's application health check reads the latest results.

## Adding a health check endpoint to your Laravel app

Oh Dear sends an HTTP request to your application, which responds with JSON containing the health check results. Set `OhDearPath` to register this endpoint.

```go
func healthPackage() *health.Package {
	return health.New(func(cfg *health.Config) {
		cfg.OhDearPath = "/oh-dear-health-check-results"
	})
}
```

Add the package to `Options.Packages` in `bootstrap/app.go`. Set `OH_DEAR_HEALTH_CHECK_SECRET` in your application's environment to the secret shown in Oh Dear's application health settings. You can also set `Config.OhDearSecret` in code. The endpoint requires a secret and startup fails without it.

## Adding health checks

Now that you have registered an endpoint, [add some checks to your app](../basic-usage/registering-your-first-check.md).

## Configuring the health check at Oh Dear

In Oh Dear's application health settings, fill in your application's full endpoint URL and the same secret. Oh Dear sends the secret in the `oh-dear-health-check-secret` header. A missing or incorrect secret returns 403.

The response contains `finishedAt` and `checkResults`, using the same field names as the PHP package. Oh Dear reads the check statuses even when the response status is 200.

## Avoid stored results and sending notifications locally

Oh Dear notifies you when something goes wrong, so you can disable notifications from the package itself.

If you don't want to persist results locally, use an in-memory store. Keep a store configured because the endpoint reads it after running the checks.

```go
func configureOhDear(cfg *health.Config) {
	cfg.NotificationsEnabled = false
	cfg.Stores = []health.ResultStore{&health.MemoryStore{}}
}
```

Checks run on each request by default. Set `FreshResults = false` if Oh Dear should read results collected by your scheduler instead. In that case, use a persistent store shared by the scheduler and web process.
