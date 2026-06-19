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

	packages, err := LoadPackages(config, repo)

	c := Congoco{
		Config:   config,
		Repo:     repo,
		Packages: packages,
	}
	return &c, nil
}

func (c *Congoco) Hello() {
	res, _ := json.Marshal(c.Packages)
	fmt.Println(string(res))
}
