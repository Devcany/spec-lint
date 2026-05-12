# spec-lint

Go CLI tool zur statischen Analyse von Markdown-Specs vor LLM- oder Dev-Uebergabe.

Findet fehlende Scopes, OS-Annahmen, offene Variablen und widersprüchliche Begriffe —
bevor sie teure Missverstaendnisse produzieren.

## Installation

```
go install github.com/Devcany/spec-lint@latest
```

## Schnellstart

```
spec-lint meine-spec.md
```

## Dokumentation

- [Tutorial: Erste Spec linten](docs/tutorial.md)
- [Reference: Checks, Flags, Exit-Codes](docs/reference.md)
- [How-To: CI-Integration](docs/how-to/ci-integration.md)
- [Explanation: Warum Spec-Linting](docs/explanation.md)

## License

MIT
