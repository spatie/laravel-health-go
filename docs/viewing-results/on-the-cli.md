---
title: On the CLI
weight: 2
---

View the latest stored results with:

```sh
laravel health:list
```

Add `--fresh` to run the checks first. Add `--do-not-send-notifications` to suppress delivery during that fresh run. The list displays each check label, status and short summary. No results displays a message rather than an empty table. `health:check` is the command for unattended scheduled runs.
