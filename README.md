# spec-lint

A Go CLI tool that analyzes Markdown specification files before LLM/dev handoff and provides structured feedback.

Catches common spec-writing issues: missing scope definitions, OS assumptions, open variables (TODO/TBD), and contradictory terminology — before they cause expensive misunderstandings.

## Installation

```bash
go install github.com/Devcany/spec-lint@latest
```

Or build from source:

```bash
git clone https://github.com/Devcany/spec-lint
cd spec-lint
go build -o spec-lint .
```

## Usage

```bash
spec-lint <datei.md> [--ai] [--json]
```

### Flags

| Flag | Description |
|------|-------------|
| `--ai` | Enable Claude API analysis (requires `ANTHROPIC_API_KEY`) |
| `--json` | Structured JSON output for downstream processing |

### Examples

Plain-text output:
```
$ spec-lint my-spec.md
[warn] SCOPE001 (line 3): Kein klar definierter Aufgabenbereich erkennbar
[warn] VAR001 (line 17): Offene Variable erkannt: "TODO"
2 Problem(e) gefunden.
```

JSON output:
```
$ spec-lint my-spec.md --json
{
  "results": [
    { "line": 3, "level": "warn", "code": "SCOPE001", "message": "Kein klar definierter Aufgabenbereich erkennbar" },
    { "line": 17, "level": "warn", "code": "VAR001", "message": "Offene Variable erkannt: \"TODO\"" }
  ]
}
```

Stub (current):
```
$ spec-lint my-spec.md
[stub] 0 Probleme gefunden in my-spec.md
```

## Check Categories

| Code | Category | Description |
|------|----------|-------------|
| `SCOPE001` | Scope clarity | No clearly defined task scope |
| `OS001` | OS/format assumption | No OS specified despite paths/scripts present |
| `VAR001` | Open variables | TODO / TBD / ??? / PLACEHOLDER detected |
| `CON001` | Contradiction | Same term used with different meanings |

## License

MIT
