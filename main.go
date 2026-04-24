package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Devcany/spec-lint/internal/checker"
)

const usage = `Usage: spec-lint <datei.md> [--ai] [--json]

Flags:
  --ai    Claude-API-Analyse aktivieren (benötigt ANTHROPIC_API_KEY)
  --json  Strukturiertes JSON-Output statt Plain-Text

Exit-Codes:
  0  Keine Fehler
  1  Ungültige Argumente oder Datei nicht gefunden
`

const separator = "────────────────────────────────────"

func calcScore(results []checker.Result) int {
	score := 10
	for _, r := range results {
		switch r.Level {
		case "error":
			score -= 2
		case "warn":
			score -= 1
		}
	}
	if score < 0 {
		score = 0
	}
	return score
}

func isReady(results []checker.Result, score int) bool {
	if score < 8 {
		return false
	}
	for _, r := range results {
		if r.Level == "error" {
			return false
		}
	}
	return true
}

func printPlain(path string, results []checker.Result) {
	score := calcScore(results)
	ready := isReady(results, score)

	fmt.Printf("spec-lint: analyse von '%s'\n", filepath.Base(path))
	fmt.Println(separator)

	if len(results) == 0 {
		fmt.Println("✓ Keine Probleme gefunden")
	} else {
		for _, r := range results {
			icon := "⚠"
			if r.Level == "error" {
				icon = "✗"
			}
			fmt.Printf("%s Z.%-4d %-8s %s\n", icon, r.Line, r.Code, r.Message)
		}
	}

	fmt.Println(separator)

	readyStr := "nicht übergabe-ready"
	if ready {
		readyStr = "übergabe-ready ✓"
	}
	fmt.Printf("Score: %d/10 — %s\n", score, readyStr)

	errors, warns := 0, 0
	for _, r := range results {
		if r.Level == "error" {
			errors++
		} else {
			warns++
		}
	}
	fmt.Printf("Fehler: %d  Warnungen: %d\n", errors, warns)
}

func printJSON(path string, results []checker.Result) {
	score := calcScore(results)
	ready := isReady(results, score)

	if results == nil {
		results = []checker.Result{}
	}

	type output struct {
		File    string           `json:"file"`
		Score   int              `json:"score"`
		Ready   bool             `json:"ready"`
		Results []checker.Result `json:"results"`
	}

	out := output{
		File:    filepath.Base(path),
		Score:   score,
		Ready:   ready,
		Results: results,
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(out)
}

func main() {
	var aiFlag, jsonFlag bool
	var mdPath string

	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Fehler: Keine Datei angegeben.")
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	for _, arg := range args {
		switch arg {
		case "--ai":
			aiFlag = true
		case "--json":
			jsonFlag = true
		case "--help", "-h":
			fmt.Fprint(os.Stderr, usage)
			return
		default:
			if strings.HasPrefix(arg, "--") {
				fmt.Fprintf(os.Stderr, "Fehler: Unbekanntes Flag '%s'.\n%s", arg, usage)
				os.Exit(1)
			}
			if mdPath != "" {
				fmt.Fprintf(os.Stderr, "Fehler: Mehrere Dateipfade angegeben.\n%s", usage)
				os.Exit(1)
			}
			mdPath = arg
		}
	}

	if mdPath == "" {
		fmt.Fprintln(os.Stderr, "Fehler: Keine Datei angegeben.")
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	if strings.ToLower(filepath.Ext(mdPath)) != ".md" {
		fmt.Fprintf(os.Stderr, "Fehler: '%s' ist keine Markdown-Datei (.md erforderlich).\n", mdPath)
		os.Exit(1)
	}

	content, err := os.ReadFile(mdPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fehler: Datei '%s' konnte nicht gelesen werden: %v\n", mdPath, err)
		os.Exit(1)
	}

	results := checker.Run(string(content))

	if aiFlag {
		apiKey := os.Getenv("ANTHROPIC_API_KEY")
		if apiKey == "" {
			fmt.Fprintln(os.Stderr, "Warnung: --ai gesetzt aber ANTHROPIC_API_KEY nicht gefunden. AI-Analyse übersprungen.")
		} else {
			fmt.Fprintln(os.Stderr, "Info: --ai aktiviert, aber noch nicht implementiert (Päckchen 2).")
		}
	}

	if jsonFlag {
		printJSON(mdPath, results)
		return
	}

	printPlain(mdPath, results)
}
