package config

import (
	"fmt"
	"strings"

	"tvm/internal/spec"
	"tvm/internal/stringx"
)

func stripTomlComment(line string) string {
	inQuote := false
	var quote rune
	for i, r := range line {
		if (r == '\'' || r == '"') && (i == 0 || line[i-1] != '\\') {
			if !inQuote {
				inQuote = true
				quote = r
			} else if quote == r {
				inQuote = false
			}
		}
		if r == '#' && !inQuote {
			return line[:i]
		}
	}
	return line
}

func decodeTomlString(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
			value = value[1 : len(value)-1]
		}
	}
	value = strings.ReplaceAll(value, `\"`, `"`)
	return value
}

func encodeTomlString(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func writeTomlMap(b *strings.Builder, values map[string]string) {
	for _, key := range stringx.SortedMapKeys(values) {
		b.WriteString(key)
		b.WriteString(" = ")
		b.WriteString(encodeTomlString(values[key]))
		b.WriteString("\n")
	}
}

func rejectDuplicateKey(section string, key string, seen map[string]int) error {
	identity := section + "." + key
	if firstLine, ok := seen[identity]; ok {
		return fmt.Errorf("duplicate key %q in [%s] section, first defined at line %d", key, section, firstLine)
	}
	seen[identity] = 0
	return nil
}

// ParseConfig parsuje dane w formacie TOML i zwraca konfigurację Config.
// Obsługuje sekcje [settings], [tools] i [env]. Sprawdza duplikaty kluczy oraz nieznane sekcje.
//
// Parametry:
//   - data: surowy tekst w formacie TOML
//
// Zwraca:
//   - sparsowana konfiguracja Config
//   - błąd gdy parsowanie się nie powiodło
func ParseConfig(data string) (Config, error) {
	cfg := New()
	section := ""
	seen := map[string]int{}
	seenSections := map[string]int{}
	lines := strings.Split(data, "\n")
	for lineNo, raw := range lines {
		raw = strings.TrimRight(raw, "\r")
		line := stripTomlComment(raw)
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "["), "]"))
			switch section {
			case "settings", "tools", "env":
				if firstLine, ok := seenSections[section]; ok {
					return Config{}, fmt.Errorf("duplicate [%s] section, first defined at line %d", section, firstLine)
				}
				seenSections[section] = lineNo + 1
			default:
				return Config{}, fmt.Errorf("unknown section %q at line %d", section, lineNo+1)
			}
			continue
		}
		idx := strings.Index(line, "=")
		if idx < 0 {
			return Config{}, fmt.Errorf("expected key = value at line %d", lineNo+1)
		}
		key := strings.TrimSpace(line[:idx])
		if key == "" {
			return Config{}, fmt.Errorf("empty key in [%s] section at line %d", section, lineNo+1)
		}
		value := strings.TrimSpace(line[idx+1:])
		value = decodeTomlString(value)
		switch section {
		case "settings":
			if key != "store_dir" {
				return Config{}, fmt.Errorf("unknown setting %q at line %d", key, lineNo+1)
			}
			if err := rejectDuplicateKey(section, key, seen); err != nil {
				return Config{}, err
			}
			cfg.Settings[key] = value
		case "tools":
			key = strings.ToLower(key)
			if !spec.ValidToolName(key) {
				return Config{}, fmt.Errorf("invalid tool name %q at line %d", key, lineNo+1)
			}
			if err := rejectDuplicateKey(section, key, seen); err != nil {
				return Config{}, err
			}
			cfg.Tools[key] = value
		case "env":
			if err := ValidateEnvKey(key); err != nil {
				return Config{}, fmt.Errorf("%w at line %d", err, lineNo+1)
			}
			if err := rejectDuplicateKey(section, key, seen); err != nil {
				return Config{}, err
			}
			cfg.Env[key] = value
		default:
			return Config{}, fmt.Errorf("key %q outside a section at line %d", key, lineNo+1)
		}
	}
	return cfg, nil
}

// FormatConfig formatuje konfigurację Config do łańcucha w formacie TOML.
// Sekcja [tools] jest zawsze wypisywana; sekcje [settings] i [env] tylko gdy zawierają wpisy.
//
// Parametry:
//   - cfg: konfiguracja do sformatowania
//
// Zwraca:
//   - łańcuch w formacie TOML
func FormatConfig(cfg Config) string {
	var b strings.Builder
	if len(cfg.Settings) > 0 {
		b.WriteString("[settings]\n")
		writeTomlMap(&b, cfg.Settings)
		b.WriteString("\n")
	}
	b.WriteString("[tools]\n")
	writeTomlMap(&b, cfg.Tools)
	b.WriteString("\n")
	if len(cfg.Env) > 0 {
		b.WriteString("[env]\n")
		writeTomlMap(&b, cfg.Env)
	}
	return b.String()
}
