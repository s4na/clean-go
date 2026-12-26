// Command mutation runs selected fault injections without editing the checkout.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func main() {
	list := flag.Bool("list", false, "list mutation IDs and their target tests")
	flag.Parse()
	if err := run(flag.Args(), *list); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ids []string, list bool) error {
	want := make(map[string]bool)
	for _, id := range ids {
		want[id] = true
	}
	var selected []mutation
	for _, m := range cases {
		if len(ids) == 0 || want[m.id] {
			selected = append(selected, m)
			delete(want, m.id)
		}
	}
	if len(want) > 0 || len(selected) == 0 {
		return fmt.Errorf("unknown or empty selection %q (use -list)", ids)
	}
	if list {
		for _, m := range selected {
			fmt.Println(m.id, m.file, m.test)
		}
		return nil
	}

	// Several mutations can share a test. Require a clean pass once per target.
	passed := make(map[string]bool)
	for _, m := range selected {
		key := filepath.Dir(m.file) + "/" + m.test
		if !passed[key] {
			failed, err := m.check("")
			if err != nil {
				return fmt.Errorf("baseline %s: %w", key, err)
			}
			if failed {
				return fmt.Errorf("baseline %s already fails with %q", key, m.assertion)
			}
			passed[key] = true
		}
	}

	killed := 0
	for _, m := range selected {
		detected, err := m.mutate()
		if err != nil {
			return fmt.Errorf("invalid run %s (%s): %w", m.id, m.test, err)
		}
		if detected {
			killed++
			fmt.Println("KILLED", m.id, m.test)
		} else {
			fmt.Println("SURVIVED", m.id, m.test)
		}
	}
	fmt.Printf("%d/%d killed\n", killed, len(selected))
	if killed != len(selected) {
		return errors.New("some mutations survived")
	}
	return nil
}

func (m mutation) mutate() (detected bool, err error) {
	src, err := filepath.Abs(m.file)
	if err != nil {
		return false, err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return false, err
	}
	if n := bytes.Count(data, []byte(m.before)); n != 1 {
		return false, fmt.Errorf("expected one match for %q in %s, found %d", m.before, m.file, n)
	}

	tmp, err := os.MkdirTemp("", "clean-go-mutation-*")
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(tmp)) }()
	changed := filepath.Join(tmp, "mutant.go")
	if err := os.WriteFile(changed, bytes.Replace(data, []byte(m.before), []byte(m.after), 1), 0600); err != nil {
		return false, err
	}
	overlay := filepath.Join(tmp, "overlay.json")
	mapping, err := json.Marshal(map[string]map[string]string{"Replace": {src: changed}})
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(overlay, mapping, 0600); err != nil {
		return false, err
	}
	return m.check(overlay)
}

func (m mutation) check(overlay string) (bool, error) {
	args := []string{"test", "-json", "-count=1", "-mod=readonly", "-timeout=1m", "-run", "^" + regexp.QuoteMeta(m.test) + "$"}
	if overlay != "" {
		args = append(args, "-overlay", overlay)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", append(args, "./"+filepath.Dir(m.file))...)
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return false, fmt.Errorf("go test: %w\n%s", err, out)
	}
	return m.classify(out, cmd.ProcessState.ExitCode())
}

// Go 1.27 marks t.Error and t.Fatal output separately from ordinary logs.
// A failing exit status alone can also mean a build failure or a panic.
func (m mutation) classify(out []byte, code int) (bool, error) {
	dec := json.NewDecoder(bytes.NewReader(out))
	var ran, assertion, finished bool
	var test, pkg string
	for {
		var e struct{ Action, Test, Output, OutputType string }
		if err := dec.Decode(&e); err == io.EOF {
			break
		} else if err != nil {
			return false, fmt.Errorf("decode go test: %w\n%s", err, out)
		}
		if e.Action == "build-fail" || strings.Contains(e.Output, "panic:") || strings.Contains(e.Output, "fatal error:") {
			return false, fmt.Errorf("abnormal termination\n%s", out)
		}
		switch e.Test {
		case "":
			if e.Action == "pass" || e.Action == "fail" {
				pkg = e.Action
			}
			if e.OutputType == "frame" && e.Output == "FAIL\n" {
				finished = true
			}
		case m.test:
			switch e.Action {
			case "run":
				ran = true
			case "pass", "fail", "skip":
				test = e.Action
			case "output":
				if e.OutputType == "error" && strings.Contains(e.Output, m.assertion) {
					assertion = true
				}
			}
		}
	}
	if ran && test == "pass" && pkg == "pass" && code == 0 {
		return false, nil
	}
	if ran && test == "fail" && pkg == "fail" && code == 1 && assertion && finished {
		return true, nil
	}
	return false, fmt.Errorf("expected %s to pass or fail with %q\n%s", m.test, m.assertion, out)
}
