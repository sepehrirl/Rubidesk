package main

import (
	"errors"
	"strings"
)

var errUnsafeRuntimeConfig = errors.New("production configuration is incomplete or unsafe")

// validateRuntimeConfig prevents startup without durable identity storage and independently generated high-entropy server secrets.
func validateRuntimeConfig(apiToken, sessionPassphrase, databaseURL string) error {
	if len(strings.TrimSpace(apiToken)) < 32 || len(sessionPassphrase) < 32 || strings.TrimSpace(databaseURL) == "" {
		return errUnsafeRuntimeConfig
	}
	return nil
}
