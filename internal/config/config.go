package config

import (
	"log"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	RootPckgName string `yaml:"root_pckg_name"`
}

func New() (*Config, error) {
	c := Config{}

	data, err := os.ReadFile("config.yaml")
	if err != nil {
		return nil, err
	}

	err = yaml.Unmarshal([]byte(data), &c)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	return &c, nil
}
