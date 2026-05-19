package config

import (
	"io"

	"gopkg.in/yaml.v3"
)

type ServiceConfig struct {
	Services []Service `yaml:"services"`
}

type Service struct {
	Name string `yaml:"name"`
	Url  string `yaml:"url"`
}

func LoadData(r io.Reader) (services []Service, err error) {
	var config ServiceConfig
	err = yaml.NewDecoder(r).Decode(&config)
	return config.Services, err
}
