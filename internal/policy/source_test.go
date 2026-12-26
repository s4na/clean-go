package policy

import (
	"strings"
	"testing"
)

func parseSource(settings string) (Config, error) {
	return Parse([]byte(`{"module":"shop","layers":{"app":{"dirs":["app"]},"store":{"dirs":["db"]}},"source":`+settings+`}`), "shop")
}

func TestSourceSettings(t *testing.T) {
	for _, settings := range []string{
		`{"packageRoot":".","packages":{".":["app"],"app":[]}}`,
		`{"packageRoot":"internal","packages":{"item/store":["item","shared"],"item":[]},"openPackages":["shared"]}`,
		`{"sqlLayers":["store"],"sqlExceptions":["app/backup.go","main.go"]}`,
		`{"requireReasons":["declscope:shared","declscope:shared(test)","declscope:ignore","nolint:errcheck"]}`,
	} {
		c, err := parseSource(settings)
		if err != nil || c.Source == nil || c.NeedsTypes() {
			t.Errorf("%s: expected source checks without type information, got %v, %v", settings, c.Source, err)
		}
	}
}

func TestSourceNullScope(t *testing.T) {
	// Previous versions accept null in optional layer lists.
	_, err := Parse([]byte(`{"module":"shop","layers":{"app":{"dirs":["."],"allow":null}},"source":{"requireReasons":["nolint"]}}`), "shop")
	if err != nil {
		t.Fatal(err)
	}
}

func TestInvalidSourceSettings(t *testing.T) {
	for _, tc := range []struct{ settings, want string }{
		{`{}`, "source"},
		{`null`, "null"},
		{`{"packages":{"a":[]}}`, "packageRoot"},
		{`{"packageRoot":"internal"}`, "packages"},
		{`{"packageRoot":"..","packages":{"a":[]}}`, "packageRoot"},
		{`{"packageRoot":"internal","packages":{"../a":[]}}`, "packages"},
		{`{"packageRoot":"internal","packages":{"a":null}}`, "null"},
		{`{"packageRoot":"internal","packages":{"a":["a"]}}`, "packages.a"},
		{`{"packageRoot":"internal","packages":{"a":["b","b"],"b":[]}}`, "packages.a"},
		{`{"packageRoot":"internal","packages":{"z":["unknown"],"a":["missing"]}}`, "packages.a"},
		{`{"packageRoot":"internal","packages":{"a":[]},"openPackages":["a"]}`, "openPackages"},
		{`{"packageRoot":"internal","packages":{"a":[]},"openPackages":["b","b"]}`, "openPackages"},
		{`{"packageRoot":"internal","packages":{"a":[]},"openPackages":["../b"]}`, "openPackages"},
		{`{"sqlLayers":[]}`, "sqlLayers"},
		{`{"sqlLayers":["missing"]}`, "sqlLayers"},
		{`{"sqlLayers":["store","store"]}`, "sqlLayers"},
		{`{"sqlExceptions":["app/backup.go"]}`, "sqlLayers"},
		{`{"sqlLayers":["store"],"sqlExceptions":["db/sub/allowed.go"]}`, "already allowed"},
		{`{"sqlLayers":["store"],"sqlExceptions":["app/a.go","app/a.go"]}`, "sqlExceptions"},
		{`{"sqlLayers":["store"],"sqlExceptions":["../app/a.go"]}`, "sqlExceptions"},
		{`{"sqlLayers":["store"],"sqlExceptions":["app/a_test.go"]}`, "sqlExceptions"},
		{`{"sqlLayers":["store"],"sqlExceptions":["app/_ignored.go"]}`, "sqlExceptions"},
		{`{"sqlLayers":["store"],"sqlExceptions":["app/a.sql"]}`, "sqlExceptions"},
		{`{"sqlLayers":["store"],"requireReasons":null}`, "null"},
		{`{"requireReasons":[]}`, "requireReasons"},
		{`{"requireReasons":[null]}`, "null"},
		{`{"requireReasons":["//declscope:shared"]}`, "requireReasons"},
		{`{"requireReasons":["declscope:ignore rule"]}`, "requireReasons"},
		{`{"requireReasons":["nolint","nolint"]}`, "requireReasons"},
	} {
		if _, err := parseSource(tc.settings); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want error containing %q, got %v", tc.settings, tc.want, err)
		}
	}
}
