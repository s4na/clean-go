package main

import (
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	seen := make(map[string]bool)
	for _, m := range cases {
		if m.id == "" || seen[m.id] || m.file == "" || m.test == "" || m.before == "" || m.before == m.after || m.assertion == "" {
			t.Errorf("duplicate ID or invalid mutation: %+v", m)
		}
		seen[m.id] = true
	}
}

func TestClassify(t *testing.T) {
	m := mutation{test: "TestRule", assertion: "expected a violation"}
	const (
		run       = `{"Action":"run","Test":"TestRule"}`
		pass      = `{"Action":"pass","Test":"TestRule"}{"Action":"pass"}`
		assertion = `{"Action":"output","Test":"TestRule","OutputType":"error","Output":"    example_test.go:2: expected a violation\n"}`
		failed    = `{"Action":"fail","Test":"TestRule"}`
		done      = `{"Action":"output","OutputType":"frame","Output":"FAIL\n"}{"Action":"fail"}`
		killed    = run + assertion + failed + done
	)
	for _, tt := range []struct {
		name, events      string
		code              int
		detected, invalid bool
	}{
		{"survived", run + pass, 0, false, false},
		{"killed", killed, 1, true, false},
		{"missing", `{"Action":"pass"}`, 0, false, true},
		{"skip", run + `{"Action":"skip","Test":"TestRule"}{"Action":"pass"}`, 0, false, true},
		{"log", strings.Replace(killed, `"error"`, `"log"`, 1), 1, false, true},
		{"other test", strings.ReplaceAll(killed, "TestRule", "TestOther"), 1, false, true},
		{"other error", strings.Replace(killed, m.assertion, "file not found", 1), 1, false, true},
		{"panic", run + assertion + `{"Output":"panic: crashed"}` + failed + done, 1, false, true},
		{"timeout", run + assertion + `{"Output":"panic: test timed out after 1m0s"}`, 1, false, true},
		{"build", `{"Action":"build-fail"}{"Action":"fail"}`, 1, false, true},
		{"truncated", run + assertion + failed + `{"Action":"fail"}`, 1, false, true},
		{"bad exit", killed, 2, false, true},
		{"non-json", killed + "bad output", 1, false, true},
	} {
		got, err := m.classify([]byte(tt.events), tt.code)
		if got != tt.detected || (err != nil) != tt.invalid {
			t.Errorf("%s: detected=%v, err=%v", tt.name, got, err)
		}
	}
}
