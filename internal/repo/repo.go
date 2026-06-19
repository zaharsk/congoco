package repo

import (
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing/object"
)

type Repo struct {
	Commits *[]Commit
}

func New() (*Repo, error) {
	r := Repo{}

	repo, err := git.PlainOpenWithOptions(".", &git.PlainOpenOptions{
		DetectDotGit: true,
	})
	if err != nil {
		return nil, err
	}
	defer repo.Close()

	commits, err := getCommits(repo)
	if err != nil {
		return nil, err
	}

	r.Commits = commits

	return &r, nil
}

func getCommits(r *git.Repository) (*[]Commit, error) {
	ref, err := r.Head()
	if err != nil {
		return nil, err
	}

	logOptions := &git.LogOptions{
		From: ref.Hash(),
	}

	repoCommits, err := r.Log(logOptions)
	if err != nil {
		return nil, err
	}
	commits := []Commit{}

	err = repoCommits.ForEach(func(repoCommit *object.Commit) error {
		parent, err := repoCommit.Parent(0)
		if err != nil {
			// initial commit
			return nil
		}

		patch, err := parent.Patch(repoCommit)
		if err != nil {
			return err
		}

		subject, cType, scope, breakingChange, err := ParseMessage(repoCommit.Message)

		commit := Commit{
			Hash:           repoCommit.Hash.String(),
			Message:        repoCommit.Message,
			Subject:        subject,
			Type:           cType,
			Scope:          scope,
			BreakingChange: breakingChange,
			Files:          []string{},
			Tags:           []string{},
		}

		for _, stat := range patch.Stats() {
			commit.Files = append(commit.Files, stat.Name)
		}

		commits = append(commits, commit)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &commits, nil
}
