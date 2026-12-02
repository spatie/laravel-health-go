---
title: Using secret token
weight: 1
---

Health results can contain sensitive information. Protect endpoints with a secret token or your own authorization middleware.

Set `HEALTH_SECRET_TOKEN` in the host environment or `Config.SecretToken` in the registration callback. The caller must send the same value in `X-Secret-Token`. Comparison is constant-time. Missing or incorrect headers return 403 before running checks.

The built-in secret protects `Simple`, `JSONResults` and `Page`. An empty configured token disables that protection. Routes are never registered automatically except the explicitly enabled Oh Dear route, which always requires its separate Oh Dear secret.

Use HTTPS and avoid tokens in query strings. Browser dashboard sessions are better protected with the host application's authentication middleware. Keep credentials out of metadata, labels and notification messages.
