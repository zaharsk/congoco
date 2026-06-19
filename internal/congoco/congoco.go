package congoco

import (
	"fmt"

	"congoco/internal/config"
)

type Congoco struct {
	*config.Config
	// *git.Git
}

func New() (*Congoco, error) {
	config, err := config.New()
	if err != nil {
		panic(err)
	}

	// git, err := git.New()
	// if err != nil {
	// 	panic(err)
	// }

	c := Congoco{
		Config: config,
		// Git:    git,
	}
	return &c, nil
}

func (c *Congoco) Hello() {
	for name, pckg := range c.Config.Packages {
		fmt.Println(name)
		fmt.Println("ChangelogFile: ", pckg.ChangelogFile)
		fmt.Println("ChangelogPath: ", pckg.ChangelogPath)
		fmt.Println("Include: ", pckg.Include)
		fmt.Println("Path: ", pckg.Path)
	}
}
