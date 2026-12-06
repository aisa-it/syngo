package config

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"go.yaml.in/yaml/v3"
)

// TestYAMLExamplesKnownFields проверяет синтаксис и отсутствие устаревших ключей
// в полном и production-примерах без применения обязательной prod-валидации.
func TestYAMLExamplesKnownFields(t *testing.T) {
	for _, path := range []string{
		filepath.Join("..", "..", "config.example.yaml"),
		filepath.Join("..", "..", "deploy", "prod", "config.yaml"),
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		cfg := Default()
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		decoder.KnownFields(true)
		if err := decoder.Decode(&cfg); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		if cfg.RateLimit.RequestToken.PerSecond != 0.003 {
			t.Errorf("%s: request_token = %+v", path, cfg.RateLimit.RequestToken)
		}
	}
}
