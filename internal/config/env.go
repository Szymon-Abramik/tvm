package config

import (
	"fmt"
	"regexp"
	"strings"
)

var envKeyRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var managedEnvKeys = map[string]bool{
	"PATH":              true,
	"TVM_ACTIVE":        true,
	"TVM_SOURCE":        true,
	"TVM_PROJECT":       true,
	"TVM_HOME":          true,
	"TVM_ACTIVE_TOOLS":  true,
	"TVM_ENV_KEYS":      true,
	"TVM_ORIGINAL_PATH": true,
	"JAVA_HOME":         true,
	"NODE_HOME":         true,
	"MAVEN_HOME":        true,
	"GRADLE_HOME":       true,
	"COREPACK_HOME":     true,
	"NPM_CONFIG_PREFIX": true,
	"PNPM_HOME":         true,
	"TVM_NODE_BIN":      true,
	"TVM_NODE_INC":      true,
}

func ValidEnvKey(key string) bool {
	return envKeyRe.MatchString(key)
}

func IsManagedEnvKey(key string) bool {
	return managedEnvKeys[strings.ToUpper(key)]
}

func ValidateEnvKey(key string) error {
	if !ValidEnvKey(key) {
		return fmt.Errorf("invalid env var name %q: use names matching [A-Za-z_][A-Za-z0-9_]*", key)
	}
	if IsManagedEnvKey(key) {
		return fmt.Errorf("env var %q is managed by tvm and cannot be overridden in [env]", key)
	}
	return nil
}
