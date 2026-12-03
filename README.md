# Monitor the health of a Laravel Go application

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-health-go?style=flat-square)](https://github.com/spatie/laravel-health-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-health-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-health-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-health-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-health-go)

Monitor disk usage, databases, cache, Redis, queue workers, scheduled tasks and remote services. Store results, show a dashboard and receive notifications when checks need attention.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-health-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-health-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer.

```sh
go get github.com/spatie/laravel-health-go@v0.1.1
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    health "github.com/spatie/laravel-health-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{
            health.New(func(cfg *health.Config) {
                cfg.Checks = []health.Registration{
                    health.Register("UsedDiskSpace", health.UsedDiskSpaceCheck{}),
                    health.Register("Database", health.DatabaseCheck{}),
                }
            }),
        },
    }
}
```

This package requires Laravel Go `go.laravel.com v0.1.0`.

## Usage

```go
func checkHealth(ctx context.Context) (*health.Snapshot, error) {
    return health.From(ctx).Run(ctx, health.RunOptions{})
}
```

Pass the handler's request or a job's context. The function returns the snapshot and any run error to its caller. Schedule runs every minute or run `laravel health:check` manually. Register `health.Simple`, `health.JSONResults` or `health.Page` on your application's router for HTTP access.

The default store uses Laravel's configured cache. Checks, stores, database models, heartbeat jobs, notification channels and the dashboard renderer are replaceable. Configuration callbacks run after environment defaults.

The dashboard is the embedded Laravel view `health::dashboard`. Override it in `resources/views/vendor/health/dashboard.html`, or keep using `PageRenderer` for custom rendering. `health:list --fresh --do-not-store-results` displays and evaluates the fresh run without replacing stored results.

This is a Go port of [spatie/laravel-health](https://github.com/spatie/laravel-health). Read the [port differences](docs/introduction.md#differences-from-php) before migrating an existing installation.

See the [documentation](https://spatie.be/docs/laravel-health-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-health-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
