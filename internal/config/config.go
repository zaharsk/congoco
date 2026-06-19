package config

import (
	_ "embed"
	"os"

	"go.yaml.in/yaml/v4"
)

const (
	CustomConfigFileName = "congoco.yaml"
	RootPckgName         = "_root"
)

//go:embed default.yaml
var DefaultConfig []byte

type Package struct {
	Path          string   `yaml:"path"`
	Include       []string `yaml:"include"`
	ChangelogFile string   `yaml:"changelog_file"`
	ChangelogPath string   `yaml:"changelog_path"`
}

type Config struct {
	ChangelogFile string             `yaml:"changelog_file"`
	TagPrefix     string             `yaml:"tag_prefix"`
	Packages      map[string]Package `yaml:"packages"`
}

func New() (*Config, error) {
	c := Config{
		Packages: make(map[string]Package),
	}

	err := yaml.Unmarshal(DefaultConfig, &c)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(CustomConfigFileName)
	if err == nil {
		err := yaml.Unmarshal(data, &c)
		if err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	c.Packages[RootPckgName] = Package{
		Path:          ".",
		Include:       []string{""},
		ChangelogFile: c.ChangelogFile,
	}

	return &c, nil
}
