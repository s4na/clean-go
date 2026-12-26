//go:build clean_go_core

package main

import (
	"errors"

	"github.com/s4na/clean-go/internal/policy"
	"github.com/s4na/clean-go/internal/source"
)

func defaultConfig(module string) policy.Config {
	c := policy.Default(module)
	c.GoogleStyle, c.GeneralLint = false, false
	return c
}

// Existing policies default to both optional checks. Avoid silently dropping
// checks when someone switches from the regular binary to the core build.
func validateExtras(c policy.Config) error {
	if c.GoogleStyle || c.GeneralLint {
		return errors.New("clean_go_core requires explicit googleStyle: false and generalLint: false in .clean-go.json, or use the regular build")
	}
	if c.Source != nil && len(c.Source.RequireReasons) > 0 {
		return errors.New("source.requireReasons requires the regular build of clean-go")
	}
	return nil
}

func styleConfig([]string) ([]byte, error) {
	return nil, errors.New("config --style requires the regular build of clean-go")
}

func selectProject(bool) (string, bool, error) {
	return "", false, nil
}

func reasonCheck() source.ReasonCheck { return nil }
