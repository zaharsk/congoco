package repo

// import (
// 	"fmt"
// 	"log"

// 	"github.com/go-git/go-git/v6"
// 	"github.com/go-git/go-git/v6/plumbing/object"
// )

// type Git struct {
// 	*git.Repository
// 	Packages *[]Package
// }

// func New() (*Git, error) {
// 	repo, err := git.PlainOpen("./")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer repo.Close()

// 	packages, err := GetPackages()
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	g := Git{
// 		Repository: repo,
// 		Packages:   packages,
// 	}

// 	return &g, nil
// }

// func (g *Git) ListCommits() {
// 	ref, err := g.Repository.Head()
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	commits, err := g.Repository.Log(&git.LogOptions{
// 		From: ref.Hash(),
// 	})
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	err = commits.ForEach(func(commit *object.Commit) error {
// 		log.Println(commit.Message)

// 		parent, err := commit.Parent(0)
// 		if err != nil {
// 			// initial commit
// 			return nil
// 		}

// 		patch, err := parent.Patch(commit)
// 		if err != nil {
// 			return err
// 		}

// 		for _, stat := range patch.Stats() {
// 			log.Printf(
// 				"%s -> %s\n",
// 				commit.Hash.String()[:7],
// 				stat.Name,
// 			)
// 		}

// 		fmt.Println("")

// 		return nil
// 	})
// }
