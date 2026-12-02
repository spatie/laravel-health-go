---
title: Not storing results
weight: 5
---

If you don't want to store results, set `cfg.Stores = nil`. Runs still return their snapshot and can send notifications.

For a single run, use `RunOptions{DoNotStoreResults: true}` or `laravel health:check --do-not-store-results`.

HTTP handlers read the first configured result store after running checks. Without a store, detailed JSON returns null and the simple endpoint returns 503. Use the returned snapshot directly when you want a stateless integration.
