package lintconfig

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestLayerSideEffects(t *testing.T) {
	c, err := policy.Parse([]byte(`{
		"module": "example.com/shop",
		"layers": {
			"domain": {"dirs":["domain","core.v2"],"exactDirs":["api.v2"],"forbid":["time.Now","math/rand.Int","os.Getenv","os.Open"],"forbidGlobals":true},
			"infra": {"dirs":["domain2","coreXv2","api.v2/http","apiXv2"],"forbid":["math/rand/v2.Int","os.OpenFile","os.Getenv"]},
			"root": {"exactDirs":["."],"forbid":["time.Sleep"]}
		}
	}`), "example.com/shop")
	if err != nil {
		t.Fatal(err)
	}
	generated, err := Generate(c, false)
	if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		again, err := Generate(c, false)
		if err != nil || !bytes.Equal(generated.Data, again.Data) {
			t.Fatalf("unstable configuration: %v\n%s", err, again.Data)
		}
	}
	file := filepath.Join(t.TempDir(), "lint.json")
	if err := os.WriteFile(file, generated.Data, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("golangci-lint", "config", "verify", "-c", file).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}

	root := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(status int) string {
		t.Helper()
		cmd := exec.Command("golangci-lint", "run", "-c", file, "--allow-parallel-runners", "--show-stats=false", "--color=never", "./...")
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != status {
			t.Fatalf("expected exit %d, got %v\n%s", status, err, out)
		}
		return string(out)
	}

	write("go.mod", "module example.com/shop\n\ngo 1.27.4\n")
	write("domain/time/time.go", "package time\nfunc Now() int { return 1 }\n")
	write("domain/model.go", `package domain
import (
	time "example.com/shop/domain/time"
	v2 "math/rand/v2"
	clock "time"
	"os"
)
func F() { _ = time.Now(); _ = v2.Int(); _ = clock.Time{}; clock.Sleep(0); _ = os.OpenFile }
`)
	write("coreXv2/ok.go", "package other\nimport \"math/rand\"\nvar Count = rand.Int()\n")
	write("domain2/ok.go", "package infra\nimport \"time\"\nvar Clock = time.Now\n")
	write("app.go", "package app\nimport \"os\"\nvar Env = os.Getenv\n")
	write("api.v2/http/ok.go", "package http\nimport \"time\"\nvar Now = time.Now\n")
	write("apiXv2/ok.go", "package other\nimport \"time\"\nvar Now = time.Now\n")
	run(0)

	write("api.v2/bad.go", "package api\nimport \"time\"\nvar Now = time.Now\n")

	write("domain/sub/bad.go", `package sub
import ( t "time"; r "math/rand"; env "os" )
var State int
func F() {
	_ = t.Now()
	_ = r.Int()
	_ = env.Getenv("PORT")
}
`)
	write("core.v2/bad.go", "package more\nimport \"os\"\nfunc F() { _ = os.Open }\n")
	write("domain2/bad.go", `package infra
import ( r "math/rand/v2"; "os" )
func F() {
	_ = r.Int()
	_ = os.OpenFile
	_ = os.Getenv
}
`)
	write("root_bad.go", "package app\nimport \"time\"\nfunc F() { time.Sleep(0) }\n")
	out := run(1)
	for _, want := range []string{
		"domain/sub/bad.go:3:", "domain/sub/bad.go:5:", "domain/sub/bad.go:6:", "domain/sub/bad.go:7:",
		"core.v2/bad.go:3:", "domain2/bad.go:4:", "domain2/bad.go:5:", "domain2/bad.go:6:", "root_bad.go:3:", "api.v2/bad.go:3:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in\n%s", want, out)
		}
	}
	if strings.Count(out, "(forbidigo)") != 9 || strings.Count(out, "(gochecknoglobals)") != 2 {
		t.Fatalf("unexpected diagnostics\n%s", out)
	}
}
