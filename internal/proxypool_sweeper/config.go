// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package proxypool_sweeper

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Environment contract of the health sweeper. Default OFF: a sweep dials every
// URL of every active pool, so it must never start itself.
const (
	EnvEnabled   = "PROXY_HEALTH_SWEEPER"
	EnvInterval  = "PROXY_HEALTH_INTERVAL"
	EnvThreshold = "PROXY_HEALTH_THRESHOLD"

	DefaultInterval  = 30 * time.Minute
	DefaultThreshold = 3
)

// Config is the resolved sweeper configuration.
type Config struct {
	Enabled   bool
	Interval  time.Duration
	Threshold int
}

// ConfigFromEnv reads the three variables, falling back to the defaults on an
// unset or unparsable value. A threshold below one is meaningless (a URL would
// be dropped on its first failure), so it reads as the default.
func ConfigFromEnv() Config {
	cfg := Config{
		Enabled:   envBool(EnvEnabled),
		Interval:  DefaultInterval,
		Threshold: DefaultThreshold,
	}
	if d, err := time.ParseDuration(strings.TrimSpace(os.Getenv(EnvInterval))); err == nil && d > 0 {
		cfg.Interval = d
	}
	if n, err := strconv.Atoi(strings.TrimSpace(os.Getenv(EnvThreshold))); err == nil && n >= 1 {
		cfg.Threshold = n
	}
	return cfg
}

func envBool(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
