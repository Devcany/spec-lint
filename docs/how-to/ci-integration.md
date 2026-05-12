---
title: "How-To: spec-lint in CI einbinden"
type: how-to
audience: developer
status: draft
updated: 2026-05-12
---

# spec-lint in CI einbinden

spec-lint in einer GitHub Actions Pipeline ausfuehren, sodass Specs automatisch
geprueft werden bevor ein PR gemergt wird.

## Voraussetzungen

- GitHub-Repository mit Specs als .md-Dateien
- Go in der Pipeline verfuegbar (oder direkter Binary-Download)

## GitHub Actions

Lege diese Datei unter `.github/workflows/spec-lint.yml` ab:

```
name: spec-lint

on:
  pull_request:
    paths:
      - '**.md'

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'

      - name: Install spec-lint
        run: go install github.com/Devcany/spec-lint@latest

      - name: Lint specs
        run: |
          find . -name '*.md' -not -path './.git/*' | while read f; do
            spec-lint "$f"
          done
```

Der Job laeuft nur wenn .md-Dateien geaendert wurden. Exit-Code 1 schlaegt den
Build fehl — PR kann nicht gemergt werden solange Findings offen sind.

## Pre-commit Hook (lokal)

Alternativ als lokaler Hook vor jedem Commit:

```
#!/bin/sh
# .git/hooks/pre-commit
find . -name '*.md' -not -path './.git/*' | while read f; do
  spec-lint "$f" || exit 1
done
```

Ausfuehrbar machen:

```
chmod +x .git/hooks/pre-commit
```

## JSON-Output fuer Weiterverarbeitung

Mit --json lassen sich Ergebnisse in andere Tools pipen:

```
spec-lint meine-spec.md --json | jq '.results[] | select(.level == "warn")'
```

## Siehe auch

- [Reference: Checks](../reference.md)
- [Tutorial: Erste Spec linten](../tutorial.md)
