//go:build !clean_go_core

package main

import (
	"github.com/s4na/clean-go/internal/optional/directives"
	"github.com/s4na/clean-go/internal/optional/googlestyle"
	"github.com/s4na/clean-go/internal/optional/projectlint"
	"github.com/s4na/clean-go/internal/policy"
	"github.com/s4na/clean-go/internal/source"
)

func defaultConfig(module string) policy.Config {
	return policy.Default(module)
}

func validateExtras(policy.Config) error {
	return nil
}

func styleConfig(tags []string) ([]byte, error) {
	return googlestyle.Generate(tags)
}

func selectProject(enabled bool) (file string, standard bool, err error) {
	return projectlint.Select(enabled)
}

func reasonCheck() source.ReasonCheck { return directives.Inspect }
