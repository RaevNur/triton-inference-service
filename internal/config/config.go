package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig `yaml:"server"`
	Triton TritonConfig `yaml:"triton"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type TritonConfig struct {
	URL            string `yaml:"url"`
	ConnectTimeout int    `yaml:"connect_timeout_ms"`
	RequestTimeout int    `yaml:"request_timeout_ms"`
}

func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	decoder := yaml.NewDecoder(f)
	err = decoder.Decode(&cfg)
	if err != nil {
		return nil, err
	}

	// Override with environment variables if present
	if url := os.Getenv("TRITON_URL"); url != "" {
		cfg.Triton.URL = url
	}
	// Add other env overrides as needed
	
	return &cfg, nil
}
