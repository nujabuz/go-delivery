// Package config
package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App        app        `yaml:"app"`
	HTTPServer httpServer `yaml:"httpServer"`
	PostgreSQL postgresql `yaml:"postgresql"`
	Logger     logger     `yaml:"logger"`
}

type app struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

type httpServer struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

type postgresql struct {
	URL string `yaml:"url"`
}

type logger struct {
	Level string `yaml:"level"`
}

func New(pathToFile string) (*Config, error) {
	file, err := os.ReadFile(pathToFile)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(file, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
