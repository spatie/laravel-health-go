---
title: Using Secret Token
weight: 1
---

If you want a simple way to protect an endpoint from unwanted access over the internet, you can use a secret token.

## Usage

Define the secret token in your application's `.env` file:

```env
HEALTH_SECRET_TOKEN=your-secret-token
```

The `Simple`, `JSONResults` and `Page` handlers require this token when it is configured. Add `X-Secret-Token` to the request headers:

```text
X-Secret-Token: your-secret-token
```

A missing or incorrect token returns 403 before running checks. An empty configured token disables this protection. The Oh Dear endpoint uses its [own secret](../configuring-notifications/via-oh-dear.md).

## Warning

Use HTTPS to keep the token private. For a browser dashboard, consider your application's authentication middleware instead. Health results can contain sensitive information.
