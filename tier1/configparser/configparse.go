package configparser

import (
	"errors"
	"fmt"
	"strings"
)

type ParseError struct {
	Line int
	Msg  string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Msg)
}

type Config struct {
	Values map[string]string
}

func Parse(input string) (*Config, error) {
	cfg := &Config{Values: make(map[string]string)}
	lines := strings.Split(input, "\n")

	for i, raw := range lines {
		line := strings.TrimSpace(raw)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		idx := strings.Index(line, "=")
		if idx == -1 {
			return nil, &ParseError{Line: i + 1, Msg: "missing '=' separator"}
		}

		key := strings.TrimSpace(line[:idx])
		value := strings.TrimSpace(line[idx+1:])

		if key == "" {
			return nil, &ParseError{Line: i + 1, Msg: "empty key"}
		}
		for _, ch := range key {
			if !isKeyChar(ch) {
				return nil, &ParseError{Line: i + 1, Msg: fmt.Sprintf("invalid character %q in key", ch)}
			}
		}

		cfg.Values[key] = value
	}

	return cfg, nil
}

func isKeyChar(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') ||
		ch == '_'
}

var ErrInvalidKey = errors.New("invalid key")

func ParseStrict(input string) (*Config, error) {
	cfg, err := Parse(input)
	if err != nil {
		var pe *ParseError
		if errors.As(err, &pe) {

			if strings.Contains(pe.Msg, "key") || strings.Contains(pe.Msg, "character") {
				return nil, fmt.Errorf("%w: %s", ErrInvalidKey, pe.Error())
			}
		}
		return nil, err
	}
	return cfg, nil
}
