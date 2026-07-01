package config

import "os"

type Config struct {
	APIToken  string
	ModelPath string
	Port      string
}

func Load() Config {
	return Config{
		APIToken:  getenv("API_TOKEN", "change-me"),
		ModelPath: getenv("MODEL_PATH", "./model.bin"),
		Port:      getenv("PORT", "{{ cookiecutter.port }}"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
