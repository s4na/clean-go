package main

type mutation struct {
	id, file, test string
	before, after  string
	assertion      string // Distinctive fragment of the expected test error.
}

var cases = []mutation{
	{
		id: "direct-only", file: "internal/policy/design.go", test: "TestDesignCounterexample",
		before: `if denied[to] {`, after: `if from == start && denied[to] {`,
		assertion: "expected the full forbidden path",
	},
	{
		id: "short-cycles-only", file: "internal/policy/design.go", test: "TestAllThreeLayerDesigns",
		before: `if to == start {`, after: `if to == start && prev[from] == start {`,
		assertion: "without bans: cycle=true",
	},
	{
		id: "unsorted-layers", file: "internal/policy/design.go", test: "TestDesignCycle",
		before: `slices.Sorted(slices.Values(layer.Allow))`, after: `layer.Allow`,
		assertion: "expected the first cycle in lexical order",
	},
	{
		id: "accept-unknown-field", file: "internal/policy/config.go", test: "TestRejectInvalidSettings",
		before: `json.RejectUnknownMembers(true)`, after: `json.RejectUnknownMembers(false)`,
		assertion: `want error containing "Allow"`,
	},
	{
		id: "layer-prefix", file: "internal/packages/load.go", test: "TestLayerErrors",
		before: `strings.HasPrefix(pkg, base+"/")`, after: `strings.HasPrefix(pkg, base)`,
		assertion: "unexpected diagnostics:",
	},
	{
		id: "ignore-single-tag", file: "internal/packages/load.go", test: "TestLoadGraph",
		before: `if len(c.BuildTags) != 0 {`, after: `if len(c.BuildTags) > 1 {`,
		assertion: "layers: map[",
	},
	{
		id: "package-prefix", file: "internal/packages/paths.go", test: "TestShortestPaths",
		before: `strings.HasPrefix(pkg, target+"/")`, after: `strings.HasPrefix(pkg, target)`,
		assertion: "unexpected paths:",
	},
	{
		id: "prefer-longer", file: "internal/packages/paths.go", test: "TestShortestPaths",
		before: `d < dist[next]`, after: `d > dist[next]`,
		assertion: "diagnostic 2:",
	},
	{
		id: "last-tie", file: "internal/packages/paths.go", test: "TestShortestPaths",
		before: `d < dist[next]`, after: `d <= dist[next]`,
		assertion: "diagnostic 2:",
	},
	{
		id: "deny-same-layer", file: "internal/lintconfig/depguard.go", test: "TestSingleLayerNeedsNoDepguard",
		before: `if c.AllowsImport(from, to) {`, after: `if from != to && c.AllowsImport(from, to) {`,
		assertion: "a single layer should allow all imports",
	},
	{
		id: "allow-children", file: "internal/lintconfig/depguard.go", test: "TestDepguardDirectoryBoundaries",
		before: `denyImport(path.Join(c.Module, dir), dir != ".", desc)`, after: `denyImport(path.Join(c.Module, dir), false, desc)`,
		assertion: "missing domain/a.go:2:",
	},
}
