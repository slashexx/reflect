package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds the reflect configuration.
type Config struct {
	Target    string `yaml:"target"`
	ProxyPort int    `yaml:"proxy_port"`
	OutputDir string `yaml:"output_dir"`
}

// Defaults returns a config with default values.
func Defaults() *Config {
	return &Config{
		ProxyPort: 9090,
		OutputDir: ".",
	}
}

// Load reads config from a YAML file. Missing files are not an error.
func Load(path string) (*Config, error) {
	cfg := Defaults()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
