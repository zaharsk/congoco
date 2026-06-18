package config

type Config struct {
	RootPckName string
}

func New() (*Config, error) {
	c := Config{
		RootPckName: "_root",
	}
	return &c, nil
}
