---
title: "Tutorial: Erste Spec linten"
type: tutorial
audience: developer
status: draft
updated: 2026-05-12
---

# Erste Spec linten

In 5 Minuten: spec-lint installieren, eine fehlerhafte Spec analysieren, Output lesen.

## Voraussetzungen

- Go 1.21 oder neuer installiert
- Internetzugang fuer go install

## Schritt 1: Installieren

```
go install github.com/Devcany/spec-lint@latest
```

Pruefen:

```
spec-lint --help
```

Erwartete Ausgabe: Usage-Text mit Flags und Exit-Codes.

## Schritt 2: Beispiel-Spec herunterladen

Lege diese Datei als example.md ab:

```
# Meine Aufgabe

Irgendwas soll gemacht werden mit C:\Users\test\datei.txt

Das Skript braucht eine Verbindung zur Datenbank.

Datenbank: PostgreSQL
Datenbank: MySQL

TODO: Verbindungsstring einfuegen

Der Scope ist: ???
```

## Schritt 3: Analysieren

```
spec-lint example.md
```

Erwartete Ausgabe:

```
spec-lint: analyse von 'example.md'
────────────────────────────────────
⚠ Z.1    SCOPE001 Kein klar definierter Aufgabenbereich erkennbar
⚠ Z.3    OS001    Kein Betriebssystem angegeben
⚠ Z.9    CON001   Widerspruch: "Datenbank" unterschiedlich verwendet
⚠ Z.11   VAR001   Offene Variable erkannt: "TODO"
⚠ Z.13   VAR001   Offene Variable erkannt: "???"
────────────────────────────────────
Score: 5/10 — nicht uebergabe-ready
Fehler: 0  Warnungen: 5
```

## Schritt 4: Output verstehen

Jede Zeile zeigt: Icon, Zeilennummer, Check-Code, Meldung.

- Score unter 8: Spec nicht uebergabereif.
- Alle aktuellen Checks sind warn-Level — kein hard stop, aber Handlungsbedarf.

## Schritt 5: Spec reparieren und erneut pruefen

Behebe die Findings in example.md und fuehre spec-lint erneut aus. Ziel: Score 10/10.

## Naechste Schritte

- Alle Check-Codes und ihre Bedeutung: reference.md
- spec-lint in CI einbinden: how-to/ci-integration.md
