package confmaker

import (
	"fmt"
	"os"
	"regexp"

	"gopkg.in/yaml.v3"
)

// placeholderRe matches ${VAR_NAME} or ${VAR_NAME:default}
// Group 1 = variable name, Group 2 = default value (may be empty string)
var placeholderRe = regexp.MustCompile(`\$\{([^}:]+)(?::([^}]*))?\}`)

// Load reads the YAML file at path, expands all ${VAR:default} placeholders
// using the current process environment, then unmarshals the result into cfg.
//
// cfg must be a non-nil pointer to a struct.
func Load(path string, cfg interface{}) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("configmaker: reading %q: %w", path, err)
	}

	expanded := expandPlaceholders(string(raw))

	if err := yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return fmt.Errorf("configmaker: parsing YAML: %w", err)
	}
	return nil
}

// expandPlaceholders replaces every ${VAR:default} occurrence in src with
// the resolved value and returns the resulting string.
//
// Resolution order:
//  1. os.Getenv(VAR) — the live process environment
//  2. the default value after the colon (may be empty: ${VAR:} → "")
//  3. if no colon at all (${VAR}) and VAR is unset → empty string
//
// The replacement is done on the raw YAML text before parsing, which means
// placeholders inside quoted strings, URLs, and connection strings all work
// identically — no special cases needed.
func expandPlaceholders(src string) string {
	return placeholderRe.ReplaceAllStringFunc(src, func(match string) string {
		groups := placeholderRe.FindStringSubmatch(match)
		// groups[0] = full match, groups[1] = var name, groups[2] = default
		varName := groups[1]
		defaultVal := groups[2]

		if val, ok := os.LookupEnv(varName); ok {
			return val
		}
		return defaultVal
	})
}
