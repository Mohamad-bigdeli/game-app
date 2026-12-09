package config

import (
	"log"
	"strings"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

func Load(configPath string) Config {
	k := koanf.New(".")

	// 1. Defaults
	k.Load(confmap.Provider(defaultConfig, "."), nil)

	// 2. YAML
	if configPath != "" {
		if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
			log.Printf("Warning: could not load yaml file %s: %v", configPath, err)
		}
	}

	// 3.ENV
	k.Load(env.Provider("GAMEAPP_", ".", func(s string) string {
		s = strings.TrimPrefix(s, "GAMEAPP_")
		s = strings.ToLower(s)
		s = strings.ReplaceAll(s, "__", ".")
		return s
	}), nil)

	var cfg Config
	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{
		Tag: "koanf",
	}); err != nil {
		panic(err)
	}

	return cfg
}
