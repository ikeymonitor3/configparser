// config_parser.go
package configparser

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Sentinel-ошибки
var (
	ErrInvalidConfig = errors.New("invalid config")
	ErrEmptyConfig   = errors.New("empty config")
	ErrDuplicateKey  = errors.New("duplicate key")
)

// ParseError — ошибка с контекстом парсинга
type ParseError struct {
	Line int    // номер строки (начинается с 1)
	Key  string // имя ключа (если известно)
	Msg  string // описание ошибки
	Err  error  // обёрнутая sentinel-ошибка
}

// Error возвращает строковое представление ошибки
func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: %s: %v", e.Line, e.Msg, e.Err)
}

// Unwrap возвращает обёрнутую ошибку для работы с errors.Is и errors.As
func (e *ParseError) Unwrap() error {
	return e.Err
}

// ParseConfig парсит строку в формате key=value
func ParseConfig(src string) (map[string]string, error) {
	lines := strings.Split(src, "\n")
	config := make(map[string]string)
	lineNum := 0

	// Если конфиг пустой (только пробелы/комментарии)
	isEmpty := true

	for _, line := range lines {
		lineNum++
		trimmed := strings.TrimSpace(line)

		// Пропускаем комментарии и пустые строки
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		isEmpty = false // нашлась полезная строка

		// Ищем первое вхождение '='
		eqIdx := strings.Index(trimmed, "=")
		if eqIdx == -1 {
			return nil, &ParseError{
				Line: lineNum,
				Msg:  "missing '='",
				Err:  ErrInvalidConfig,
			}
		}

		key := strings.TrimSpace(trimmed[:eqIdx])
		value := strings.TrimSpace(trimmed[eqIdx+1:])

		// Проверка: пустой ключ
		if key == "" {
			return nil, &ParseError{
				Line: lineNum,
				Msg:  "empty key",
				Err:  ErrInvalidConfig,
			}
		}

		// Проверка: пустое значение
		if value == "" {
			return nil, &ParseError{
				Line: lineNum,
				Msg:  "empty value",
				Err:  ErrInvalidConfig,
			}
		}

		// Проверка: дублирующийся ключ
		if _, exists := config[key]; exists {
			return nil, &ParseError{
				Line: lineNum,
				Key:  key,
				Msg:  fmt.Sprintf(`key %q already defined`, key),
				Err:  ErrDuplicateKey,
			}
		}

		config[key] = value
	}

	// Если не было ни одной полезной строки
	if isEmpty {
		return nil, ErrEmptyConfig
	}

	return config, nil
}

// GetInt извлекает значение по ключу и парсит как int
func GetInt(cfg map[string]string, key string) (int, error) {
	value, exists := cfg[key]
	if !exists {
		return 0, fmt.Errorf("key %q not found: %w", key, ErrInvalidConfig)
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q for key %q: %w", value, key, err)
	}

	return n, nil
}
