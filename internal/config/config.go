package config

import (
	_ "embed"
	"log"
	"os"

	"go.yaml.in/yaml/v4"
)

//go:embed default.yaml
var defaultConfig []byte

type Config struct {
	RootPckgName string `yaml:"root_pckg_name"`
}

func New() (*Config, error) {
	c := Config{}

	data, err := os.ReadFile("congoco.yaml")
	if err != nil {
		return nil, err
	}

	err = yaml.Unmarshal([]byte(data), &c)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	return &c, nil
}
