package config

import (
	"os"
	"path/filepath"

	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v2"
)

type Global struct {
	Server Server
}

type Blog struct {
	RootPath string `json:"root"` // path to save posts
}

type Server struct {
	Host     string `json:"host"`
	Blog     Blog   `json:"blog"`
	RootPath string `json:"root"` // root path to save blogs
}

// Creates a new config with default parameters.
func New() Global {
	return Global{
		Server: server{
			Host: ":80",
		},
	}
}

func Load(path string) Global {
	var c Global = New()
	file, err := os.ReadFile(path)
	if err != nil {
		log.Error().Err(err).Msg("failed to read config file")
		return c
	}
	err = yaml.Unmarshal(file, &c)
	if err != nil {
		log.Error().Err(err).Msg("failed to unmarshal config")
		return c
	}
	return c
}

func (config *Global) Save(path string) {
	path = filepath.Clean(path)
	if path == "" || path == "." {
		path = "config.yaml"
	}
	data, err := yaml.Marshal(config)
	if err != nil {
		log.Error().Err(err).Msg("failed to marshal config")
		return
	}
	err = os.WriteFile(path, data, 0o644)
	if err != nil {
		log.Error().Err(err).Msg("failed to write default config file")
		return
	}
}

func SaveDefault(path string) {
	path = filepath.Clean(path)
	if path == "" || path == "." {
		path = "config.yaml"
	}
	var c = New()
	data, err := yaml.Marshal(c)
	if err != nil {
		log.Error().Err(err).Msg("failed to marshal config")
		return
	}
	err = os.WriteFile(path, data, 0o644)
	if err != nil {
		log.Error().Err(err).Msg("failed to write default config file")
		return
	}
}
