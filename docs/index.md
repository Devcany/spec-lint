---
title: spec-lint Dokumentation
updated: 2026-05-12
---

# spec-lint

CLI-Tool zur statischen Analyse von Markdown-Specs vor LLM- oder Dev-Uebergabe.

## Inhalt

- [Tutorial: Erste Spec linten](tutorial.md) — Einstieg in 5 Minuten
- [Reference: Checks](reference.md) — Alle Check-Codes, Flags, Exit-Codes, Score-Logik
- [How-To: CI-Integration](how-to/ci-integration.md) — GitHub Actions und Pre-commit Hook
- [Explanation: Warum Spec-Linting](explanation.md) — Hintergrund und Designentscheidungen

## Installation

```
go install github.com/Devcany/spec-lint@latest
```

## Schnellstart

```
spec-lint meine-spec.md
```
