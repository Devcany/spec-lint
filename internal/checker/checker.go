package checker

import (
	"fmt"
	"regexp"
	"strings"
)

type Result struct {
	Line    int    `json:"line"`
	Level   string `json:"level"`   // "warn" | "error"
	Code    string `json:"code"`
	Message string `json:"message"`
}

func Run(content string) []Result {
	lines := strings.Split(content, "\n")
	var results []Result
	results = append(results, checkOpenVars(lines)...)
	results = append(results, checkScopeClarity(content, lines)...)
	results = append(results, checkOSAssumptions(content, lines)...)
	results = append(results, checkContradictions(lines)...)
	return results
}

// VAR001 — Offene Platzhalter / unfertige Stellen
var varPattern = regexp.MustCompile(`(?i)\bTODO\b|\bTBD\b|\bPLACEHOLDER\b|\?\?\?|<[A-Z_]{2,}>|\bFIXME\b|\bXXX\b`)

func checkOpenVars(lines []string) []Result {
	var results []Result
	for i, line := range lines {
		match := varPattern.FindString(line)
		if match != "" {
			results = append(results, Result{
				Line:    i + 1,
				Level:   "error",
				Code:    "VAR001",
				Message: fmt.Sprintf("Offener Platzhalter gefunden: '%s'", match),
			})
		}
	}
	return results
}

// SCOPE001 — Fehlender Aufgabenbereich
var scopeKeywords = regexp.MustCompile(`(?i)\bZiel\b|\bGoal\b|\bAufgabe\b|\bTask\b|\bScope\b|\bZweck\b|\bPurpose\b|\bsoll\b|\bshould\b|\bmust\b|\bmuss\b`)

func checkScopeClarity(content string, lines []string) []Result {
	if len(lines) <= 5 {
		return nil
	}
	if scopeKeywords.MatchString(content) {
		return nil
	}
	return []Result{{
		Line:    1,
		Level:   "warn",
		Code:    "SCOPE001",
		Message: "Kein Aufgabenbereich erkennbar — fehlt ein 'Ziel:', 'Task:' oder vergleichbarer Satz",
	}}
}

// OS001 — Pfad/Script ohne OS-Angabe
var osTrigger = regexp.MustCompile(`(?i)[A-Za-z]:\\|\.bat\b|\.ps1\b|\.sh\b|\.bash\b|/home/|/root/|/etc/|\bCRLF\b|\bLF\b|line.?ending`)
var osKeywords = regexp.MustCompile(`(?i)\bWindows\b|\bLinux\b|\bmacOS\b|\bUbuntu\b|\bDebian\b|\bWSL\b|\bunix\b|\bPOSIX\b`)

func checkOSAssumptions(content string, lines []string) []Result {
	if !osTrigger.MatchString(content) {
		return nil
	}
	if osKeywords.MatchString(content) {
		return nil
	}
	// Zeile des ersten Triggers finden
	for i, line := range lines {
		if osTrigger.MatchString(line) {
			return []Result{{
				Line:    i + 1,
				Level:   "warn",
				Code:    "OS001",
				Message: "Pfad oder Script erkannt aber kein OS angegeben",
			}}
		}
	}
	return nil
}

// CON001 — Widersprüchliche Definitionen
var defPattern = regexp.MustCompile(`^[\s*#-]*([A-Za-zÄÖÜäöüß][A-Za-zÄÖÜäöüß\s]{1,30}?)[\s]*[:=][\s]*(.+)$`)

func checkContradictions(lines []string) []Result {
	type defEntry struct {
		lineNum int
		value   string
	}
	termDefs := make(map[string][]defEntry)
	termOrder := []string{}

	for i, line := range lines {
		m := defPattern.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		term := strings.ToLower(strings.TrimSpace(m[1]))
		val := strings.TrimSpace(m[2])
		// Zu kurze oder zu generische Terme überspringen
		if len(term) < 3 || len(val) < 2 {
			continue
		}
		// Markdown-Überschriften und Code-Snippets überspringen
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "```") || strings.HasPrefix(line, "    ") {
			continue
		}
		existing := termDefs[term]
		// Prüfen ob der Wert distinct ist
		duplicate := false
		for _, e := range existing {
			if strings.EqualFold(e.value, val) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			if len(existing) == 0 {
				termOrder = append(termOrder, term)
			}
			termDefs[term] = append(termDefs[term], defEntry{lineNum: i + 1, value: val})
		}
	}

	var results []Result
	for _, term := range termOrder {
		defs := termDefs[term]
		if len(defs) < 2 {
			continue
		}
		results = append(results, Result{
			Line:    defs[1].lineNum,
			Level:   "warn",
			Code:    "CON001",
			Message: fmt.Sprintf("Begriff '%s' hat widersprüchliche Definitionen in Zeile %d und %d", term, defs[0].lineNum, defs[1].lineNum),
		})
	}
	return results
}
