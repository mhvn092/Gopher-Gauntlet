package reflection_and_struct_tags

import (
	"errors"
	"strings"
	"testing"
)

type appConfig struct {
	Host  string `env:"APP_HOST" validate:"required"`
	Port  int    `env:"APP_PORT" validate:"required"`
	Debug bool   `env:"APP_DEBUG"`
}

func TestBindEnvAndValidateRequired(t *testing.T) {
	if err := BindEnv(appConfig{}, nil); !errors.Is(err, ErrNotStructPtr) {
		t.Fatalf("expected ErrNotStructPtr, got %v", err)
	}

	env := map[string]string{
		"APP_HOST":  "127.0.0.1",
		"APP_PORT":  "8080",
		"APP_DEBUG": "true",
	}
	var cfg appConfig
	err := BindEnv(&cfg, func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	})
	if err != nil {
		t.Fatalf("BindEnv error: %v", err)
	}
	if cfg.Host != "127.0.0.1" || cfg.Port != 8080 || !cfg.Debug {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if err := ValidateRequired(&cfg); err != nil {
		t.Fatalf("ValidateRequired failed on valid cfg: %v", err)
	}

	var empty appConfig
	if err := ValidateRequired(empty); err == nil || !strings.Contains(err.Error(), "Host") || !strings.Contains(err.Error(), "Port") {
		t.Fatalf("expected missing Host and Port error, got %v", err)
	}
}
