package repo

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
	Hash    string
	Message string
	Files   []string
	Tags    []string
	Type    CommitType
	Scope   string
}
