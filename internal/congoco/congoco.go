package congoco

import (
	"encoding/json"
	"fmt"

	"congoco/internal/config"
	"congoco/internal/repo"
)

type Congoco struct {
	*config.Config
	*repo.Repo
	Packages []Package
}

func New() (*Congoco, error) {
	config, err := config.New()
	if err != nil {
		panic(err)
	}

	repo, err := repo.New()
	if err != nil {
		panic(err)
	}

	packages, err := LoadPackages(config)

	c := Congoco{
		Config:   config,
		Repo:     repo,
		Packages: packages,
	}
	return &c, nil
}

func (c *Congoco) Hello() {
	for _, pckg := range c.Packages {
		res, _ := json.Marshal(pckg)
		fmt.Println(string(res))
	}
}
