// Package synapseutil содержит общие примитивы SYNGO-совместимых утилит
// командной строки: чтение YAML и скрытый ввод паролей.
package synapseutil

import (
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ReadYAMLFiles читает файлы слева направо и shallow-merge верхних секций,
// как register_new_matrix_user Synapse. Пустой YAML пропускается.
func ReadYAMLFiles(paths []string) (map[string]any, error) {
	out := map[string]any{}

	for _, path := range paths {
		data, err := os.ReadFile(path) //nolint:gosec // путь явно задаёт оператор
		if err != nil {
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}

		var current map[string]any
		if err := yaml.Unmarshal(data, &current); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}

		for key, value := range current {
			out[key] = value
		}
	}

	return out, nil
}

// StringAt возвращает строковое значение по вложенному пути YAML.
func StringAt(config map[string]any, path ...string) string {
	var current any = config

	for _, part := range path {
		object, ok := current.(map[string]any)
		if !ok {
			return ""
		}

		current = object[part]
	}

	value, _ := current.(string)

	return value
}

// ReadTrimmedFile читает файл секрета/пароля и удаляет обрамляющие пробелы,
// как одноимённые file-опции утилит Synapse.
func ReadTrimmedFile(path string) (string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // путь явно задаёт оператор
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}

	return strings.TrimSpace(string(data)), nil
}
