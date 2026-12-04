# Changelog

## v0.1.2

- Require Laravel Go v0.2.0 and adapt named cache access and Redis connection lookup.
- Preserve failed health results for missing Redis connections instead of panicking.

## v0.1.1

- Display and evaluate the fresh snapshot in `health:list` when result storage is disabled.
- Register the embedded `health::dashboard` view with Laravel so applications can override it and use native template helpers.
- `RenderPage` now requires an application context because it uses Laravel's view engine. Its signature and `PageRenderer` remain unchanged.

## v0.1.0

- Initial Go port of Spatie Laravel Health using Laravel Go v0.1.0.
- Customizable checks, result stores and database models, heartbeat jobs, notifications and dashboard rendering.
- CLI commands, protected HTTP endpoints and Oh Dear integration.
- Documentation following the PHP package's page hierarchy, with Go-specific differences documented.
