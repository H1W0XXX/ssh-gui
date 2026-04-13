package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (Config, error) {
	cfg := Defaults()

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("unmarshal config %s: %w", path, err)
	}

	if cfg.Server.Listen == "" {
		cfg.Server.Listen = Defaults().Server.Listen
	}
	if cfg.Paths.HostsFile == "" {
		cfg.Paths.HostsFile = Defaults().Paths.HostsFile
	}
	if cfg.Paths.WebDir == "" {
		cfg.Paths.WebDir = Defaults().Paths.WebDir
	}
	if cfg.Paths.ScriptsDir == "" {
		cfg.Paths.ScriptsDir = Defaults().Paths.ScriptsDir
	}
	if cfg.UI.Title == "" {
		cfg.UI.Title = Defaults().UI.Title
	}
	if cfg.UI.DefaultLanguage == "" {
		cfg.UI.DefaultLanguage = Defaults().UI.DefaultLanguage
	}
	if cfg.UI.DefaultTheme == "" {
		cfg.UI.DefaultTheme = Defaults().UI.DefaultTheme
	}

	return cfg, nil
}
