package config

import (
	"os"
	"strings"
)

func ApplyEnvironment(c Config) Config {
	for _, item := range []struct {
		key   string
		apply func(string)
	}{{"FEATURE_CONFIG_HTTP_ADDR", func(v string) { c.HTTPAddr = v }}, {"FEATURE_CONFIG_ENVIRONMENT", func(v string) { c.Environment = v }}} {
		if v := strings.TrimSpace(os.Getenv(item.key)); v != "" {
			item.apply(v)
		}
	}
	return c
}
func (c Config) Public() map[string]any {
	var out map[string]any
	out["http_addr"] = c.HTTPAddr
	out["environment"] = c.Environment
	out["shutdown_seconds"] = c.ShutdownSeconds
	return out
}
