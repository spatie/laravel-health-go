---
title: Security advisories
weight: 20
---

The PHP documentation links to an optional Composer security-advisories extension. This Go port does not run Composer or include that extension.

Use `govulncheck ./...` in your application's CI for Go vulnerability analysis. You can also [create a custom check](../basic-usage/creating-custom-checks.md) for an advisory service.
