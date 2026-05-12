---
title: Checks - Vollstaendige Referenz
type: reference
audience: developer
status: draft
updated: 2026-05-12
---

# Checks

Alle statischen Checks, Flags, Exit-Codes und Score-Logik von spec-lint.

## Check-Uebersicht

| Code | Kategorie | Level | Ausloser |
|------|-----------|-------|----------|
| SCOPE001 | Scope | warn | Kein Aufgabenbereich erkennbar |
| OS001 | Plattform | warn | Pfade/Skripte ohne OS-Angabe |
| VAR001 | Offene Variablen | warn | TODO / TBD / ??? / PLACEHOLDER |
| CON001 | Widerspruch | warn | Gleicher Begriff, unterschiedliche Bedeutung |

## SCOPE001 - Fehlender Aufgabenbereich

- **Level:** warn
- **Wirkung:** Kein klar abgegrenzter Scope erkennbar - kein Ziel, kein Out-of-scope.
- **Fix:** Abschnitt "Ziel" mit expliziter Abgrenzung ergaenzen.

## OS001 - Fehlende Plattformangabe

- **Level:** warn
- **Wirkung:** Pfade oder Shell-Kommandos vorhanden, aber kein Zielbetriebssystem genannt.
- **Fix:** Erste Zeile der Spec: Zielplattform: Linux (Ubuntu 24.04)

## VAR001 - Offene Variable

- **Level:** warn
- **Trigger:** TODO, TBD, ???, PLACEHOLDER (case-insensitive)
- **Wirkung:** Spec enthaelt unbefuellte Platzhalter - nicht uebergabereif.

## CON001 - Widerspruchliche Begriffe

- **Level:** warn
- **Wirkung:** Dasselbe Substantiv wird in derselben Spec mit unterschiedlicher Bedeutung verwendet.

## Score

| Ereignis | Auswirkung |
|----------|------------|
| Ausgangswert | 10 |
| Pro warn | -1 |
| Pro error | -2 |
| Minimum | 0 |

Uebergabe-ready: Score >= 8 und keine error-Findings.

## Flags

| Flag | Default | Beschreibung |
|------|---------|--------------|
| --json | false | JSON-Output statt Plain-Text |
| --ai | false | Claude-API-Analyse (benoetigt ANTHROPIC_API_KEY) - noch nicht implementiert |

## Exit-Codes

| Code | Bedeutung |
|------|-----------|
| 0 | Erfolgreich ausgefuehrt (auch mit Findings) |
| 1 | Ungueltige Argumente oder Datei nicht lesbar |

## Siehe auch

- Tutorial: Erste Spec linten (tutorial.md)
- How-To: CI-Integration (how-to/ci-integration.md)
