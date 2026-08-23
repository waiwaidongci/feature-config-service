package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPAddr        string
	ShutdownSeconds int
	Environment     string
}

func Load() Config {
	c := Config{HTTPAddr: ":8083", ShutdownSeconds: 10, Environment: "local"}
	if v := os.Getenv("FEATURE_CONFIG_HTTP_ADDR"); v != "" {
		c.HTTPAddr = v
	}
	if v := os.Getenv("FEATURE_CONFIG_SHUTDOWN_SECONDS"); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			c.ShutdownSeconds = n
		}
	}
	if v := os.Getenv("FEATURE_CONFIG_ENVIRONMENT"); v != "" {
		c.Environment = v
	}
	return c
}
func ParseTags(s string) map[string]string {
	out := map[string]string{}
	for _, p := range strings.Split(s, ",") {
		kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
		if len(kv) == 2 {
			out[kv[0]] = kv[1]
		}
	}
	return out
}
