---
title: On the CLI
weight: 3
---

To view the results of all checks, run this command:

```sh
go run . health:list
```

Add `--fresh` to run the checks first. Add `--no-notification` to suppress delivery during that fresh run. `--do-not-store-results` leaves the previous stored snapshot untouched. `--fail-command-on-failing-check` exits unsuccessfully when the displayed snapshot contains warning, failed or crashed results.

The list displays each check label, status and short summary. No results displays a message rather than an empty table. `health:check` is the command for unattended scheduled runs.
