package repo

import (
	"fmt"
	"strings"
)

type CommitType string

const (
	Fix      CommitType = "fix"
	Feat     CommitType = "feat"
	Build    CommitType = "build"
	Chore    CommitType = "chore"
	CI       CommitType = "ci"
	Docs     CommitType = "docs"
	Style    CommitType = "style"
	Refactor CommitType = "refactor"
	Perf     CommitType = "perf"
	Test     CommitType = "test"
)

var CommitTypeNames = map[CommitType]string{
	Fix:      "Bug Fix",
	Feat:     "Feature",
	Build:    "Build",
	Chore:    "Maintenance",
	CI:       "CI/CD",
	Docs:     "Documentation",
	Style:    "Style",
	Refactor: "Refactoring",
	Perf:     "Performance",
	Test:     "Tests",
}

type Commit struct {
	Hash           string
	Message        string
	Subject        string
	Files          []string
	Tags           []string
	Type           CommitType
	Scope          string
	BreakingChange bool
}

func ParseMessage(message string) (subject string, cType CommitType, scope string, breakingChange bool, err error) {
	subject, _, _ = strings.Cut(message, "\n")
	subject = strings.TrimSpace(subject)

	header, _, found := strings.Cut(subject, ":")
	if !found {
		return "", "", "", false, fmt.Errorf("Invalid commit message")
	}

	header, _, found = strings.Cut(header, "!")
	breakingChange = found

	cTypeStr, scopeStr, found := strings.Cut(header, "(")
	cType = CommitType(cTypeStr)
	if !found {
		return subject, cType, "", breakingChange, nil
	}

	scope, _, found = strings.Cut(scopeStr, ")")
	if !found {
		return "", "", "", false, fmt.Errorf("Invalid scope")
	}

	return subject, cType, scope, breakingChange, nil
}
