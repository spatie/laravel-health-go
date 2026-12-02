---
title: General
weight: 1
---

You can view results [on the CLI](on-the-cli.md), [on a webpage](on-a-webpage.md) or [as JSON](as-json.md). Each reads the first configured result store.

The latest snapshot has a Unix `FinishedAt` timestamp and a slice of check results. Statuses are `ok`, `warning`, `failed`, `crashed` and `skipped`. `Runner.Latest(ctx)` returns nil when there is no stored result.

The package does not impose a maximum snapshot age. Monitor the timestamp or an external heartbeat to detect a stopped scheduler when serving stored results.
