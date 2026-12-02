---
title: Security advisories
weight: 11
---

The PHP documentation links to an optional Composer security-advisories extension. This Go port does not run Composer or include that extension.

Use `govulncheck ./...` in your application's CI for Go vulnerability analysis. If you need a runtime check against an application-owned advisory service, implement a [custom check](../basic-usage/creating-custom-checks.md). No vulnerability scan is implied by installing Health.
