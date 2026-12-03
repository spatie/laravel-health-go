---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Run `staticcheck ./...` for additional Go diagnostics. Install it with `go install honnef.co/go/tools/cmd/staticcheck@latest`.

Tests use isolated `laraveltest` applications, Laravel's clock, native mail and HTTP fakes, and real database-backed queue workers. They cover application view overrides, escaping, custom models, heartbeat jobs, notifications, concurrent runs, cancellation and command exit statuses. Test scheduled work by calling `ScheduleHeartbeat` and `DispatchQueueJobs` with `client.Context()`, not by running the scheduler.
