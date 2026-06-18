package congoco

import (
	"fmt"

	"congoco/internal/config"
	"congoco/internal/git"
)

type Congoco struct {
	*config.Config
	*git.Git
}

func New() (*Congoco, error) {
	config, err := config.New()
	if err != nil {
		panic(err)
	}

	git, err := git.New()
	if err != nil {
		panic(err)
	}

	c := Congoco{
		Config: config,
		Git:    git,
	}
	return &c, nil
}

func (c *Congoco) Hello() {
	fmt.Println(c.Config.RootPckgName)
	c.Git.ListCommits()
}
