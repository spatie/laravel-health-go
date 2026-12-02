---
title: Manually running checks
weight: 4
---

All registered checks run when the command executes. You can manually run it with:

```sh
laravel health:check
```

This stores results and sends eligible notifications. Use one or more options to avoid that.

## Fail the command when a check fails

By default the command exits successfully after completed probes, including failed probes. `--fail-command-on-failing-check` returns a nonzero exit code for warning, failed or crashed results. Skipped results do not fail the command. Infrastructure errors always fail the command.

```sh
laravel health:check --fail-command-on-failing-check
```

## Avoid sending notifications

```sh
laravel health:check --no-notification
```

## Avoid storing results

```sh
laravel health:check --do-not-store-results
```

From application code, use `health.From(ctx).Run(ctx, health.RunOptions{NoNotification: true})`. Pass the request or job's context so Laravel configuration and fakes apply.
