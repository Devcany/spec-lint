---
title: "Explanation: Warum Spec-Linting"
type: explanation
audience: developer
status: draft
updated: 2026-05-12
---

# Warum Spec-Linting

## Das Problem

LLMs und Entwickler arbeiten mit dem, was in der Spec steht — nicht mit dem,
was gemeint war. Eine unklare Spec produziert plausiblen, aber falschen Output.
Der Fehler wird erst spaet sichtbar: nach der Implementierung, im Review, oder
beim Kunden.

Typische Kostenstellen einer schlechten Spec:

- Rueckfragen und Klaerungsschleifen vor dem Start
- Implementierung in die falsche Richtung
- Nacharbeit nach der Uebergabe

## Der Ansatz

spec-lint prueft Specs statisch auf bekannte Schwachstellen bevor sie uebergeben
werden. Keine KI, keine Interpretation — nur regelbasierte Muster, die erfahrungsgemaess
zu Missverstaendnissen fuehren.

Der Score (0-10) macht Spec-Qualitaet messbar. "Uebergabe-ready" ist kein
Gefuehl mehr, sondern ein definiierter Zustand.

## Was spec-lint nicht ist

spec-lint prueft Struktur und Vollstaendigkeit, nicht fachliche Korrektheit.
Eine Spec kann Score 10 erreichen und trotzdem die falsche Anforderung beschreiben.
Das Tool ersetzt kein Review — es stellt sicher, dass das Review auf einer
sauberen Grundlage stattfindet.

## Warum ein CLI

Ein CLI laesst sich in jeden Workflow einbinden: lokal, im Editor, im Pre-commit
Hook, in CI. Keine Abhaengigkeit von einer Plattform oder einem Dienst.

## Siehe auch

- [Tutorial: Erste Spec linten](tutorial.md)
- [Reference: Checks](reference.md)
