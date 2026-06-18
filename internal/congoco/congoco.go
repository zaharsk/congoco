package congoco

import (
	"congoco/internal/config"
	"fmt"
)

type Congoco struct {
	*config.Config
}

func New() (*Congoco, error) {
	config, err := config.New()
	if err != nil {
		panic(err)
	}
	c := Congoco{
		Config: config,
	}
	return &c, nil
}

func (c *Congoco) Hello() {
	fmt.Println("Congoco")
	fmt.Println(c.Config.RootPckName)
}
