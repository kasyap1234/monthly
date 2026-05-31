package config

import (
	"fmt"
	"os"

	"monthly/pkg/broker"

	"gopkg.in/yaml.v3"
)

type fileConfig struct {
	Broker string `yaml:"broker"`
}

type Config struct {
	Broker broker.Broker
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var fc fileConfig
	if err := yaml.Unmarshal(data, &fc); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if fc.Broker == "" {
		return Config{}, fmt.Errorf("config: broker must be set")
	}

	b, err := broker.New(fc.Broker)
	if err != nil {
		return Config{}, err
	}

	return Config{Broker: b}, nil
}
