package main

type mutation struct {
	id, file, test string
	before, after  string
	assertion      string // Distinctive fragment of the expected test error.
}

var cases = []mutation{
	{
		id: "skip-global-only-build", file: "internal/packages/variants.go", test: "TestSelectPurityBuilds",
		before: `if rules.ForbidGlobals {`, after: `if rules.ForbidGlobals && len(rules.Forbid) > 0 {`,
		assertion: "expected only state and clock builds to run linters",
	},
	{
		id: "trust-active-platform", file: "internal/packages/variants.go", test: "TestInvalidActivePlatform",
		before: `if !supported(current) {`, after: `if len(variants) != 0 && !supported(current) {`,
		assertion: "expected invalid active target",
	},
	{
		id: "ignore-grouped-sql", file: "internal/source/sql.go", test: "TestInspectSQL",
		before: `switch v := ast.Unparen(e).(type) {`, after: `switch v := e.(type) {`,
		assertion: "SQL findings for",
	},
	{
		id: "accept-empty-reason", file: "internal/optional/directives/reasons.go", test: "TestInspectReasons",
		before: `strings.IndexFunc(reason, unicode.IsLetter) < 0`, after: `strings.IndexFunc(reason, unicode.IsLetter) < 0 && reason == ""`,
		assertion: "directive findings =",
	},
	{
		id: "forget-tagged-import", file: "internal/source/check.go", test: "TestSourcePermissions",
		before: `delete(unused, edge{from, to})`, after: `_ = unused`,
		assertion: "source permission findings",
	},
	{
		id: "keep-unused-sql-exception", file: "internal/source/check.go", test: "TestSourcePermissions",
		before: `if !exceptions[file] {`, after: `if false {`,
		assertion: "source permission findings",
	},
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
		id: "omit-style-default", file: "internal/policy/config.go", test: "TestCheckDefaults",
		before: `GoogleStyle: true`, after: `GoogleStyle: false`,
		assertion: "init must enable both optional checks",
	},
	{
		id: "ignore-general-opt-out", file: "internal/optional/projectlint/project.go", test: "TestGeneralLint",
		before: `if !enabled {`, after: `if false {`,
		assertion: "disabled: standard=true",
	},
	{
		id: "layer-prefix", file: "internal/policy/config.go", test: "TestLayerDirectories",
		before: `strings.HasPrefix(dir, root+"/")`, after: `strings.HasPrefix(dir, root)`,
		assertion: `unexpected directory "models2"`,
	},
	{
		id: "expand-exact-dir", file: "internal/policy/config.go", test: "TestLayerDirectories",
		before: `slices.Contains(l.ExactDirs, dir)`, after: `inDirs(l.ExactDirs, dir)`,
		assertion: `unexpected directory "api/store"`,
	},
	{
		id: "expand-exact-ban", file: "internal/packages/paths.go", test: "TestExactPackagePaths",
		before: `return pkg == target })`, after: `return pkg == target || strings.HasPrefix(pkg, target+"/") })`,
		assertion: "unexpected exact package paths:",
	},
	{
		id: "ignore-single-tag", file: "internal/packages/load.go", test: "TestLoadGraph",
		before: `len(c.BuildTags) != 0`, after: `len(c.BuildTags) > 1`,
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
	{
		id: "ban-versioned-imports", file: "internal/lintconfig/depguard.go", test: "TestDepguardExactPackages",
		before: `denyImport(pkg, false, desc)`, after: `denyImport(pkg, true, desc)`,
		assertion: "expected 3 violations",
	},
	{
		id: "ignore-rand-v2", file: "internal/lintconfig/purity.go", test: "TestLayerSideEffects",
		before: `if pkg == "math/rand/v2" {`, after: `if pkg == "math/rand" {`,
		assertion: "missing domain2/bad.go:4:",
	},
	{
		id: "allow-globals", file: "internal/lintconfig/purity.go", test: "TestLayerSideEffects",
		before: `return forbid, len(globalDirs) != 0, rules`, after: `return forbid, false, rules`,
		assertion: "missing domain/sub/bad.go:3:",
	},
	{
		id: "exempt-shared-code", file: "internal/packages/features.go", test: "TestFeatureImports",
		before: `if private[to] &&`, after: `if owner[from] != "" && private[to] &&`,
		assertion: "unexpected paths:",
	},
	{
		id: "publish-feature-children", file: "internal/lintconfig/features.go", test: "TestFeatureRules",
		before: `if dir != "." {`, after: `if dir == "." {`,
		assertion: "expected five violations: exit status 1",
	},
	{
		id: "skip-style-tests", file: "internal/optional/googlestyle/style.go", test: "TestStyle",
		before: `"tests":                 true`, after: `"tests":                 false`,
		assertion: `missing "testinggoroutine:"`,
	},
	{
		id: "allow-exact-type-package", file: "internal/packages/contracts.go", test: "TestContracts",
		before: `path == deny || strings.HasPrefix(path, deny+"/")`, after: `strings.HasPrefix(path, deny+"/")`,
		assertion: "got [app/api.go:8:",
	},
	{
		id: "broaden-interface-exception", file: "internal/policy/config.go", test: "TestInterfaceProviders",
		before:    `slices.Contains(l.InterfaceProviders, pkg+"#"+name)`,
		after:     `slices.ContainsFunc(l.InterfaceProviders, func(p string) bool { return strings.HasPrefix(p, pkg+"#") })`,
		assertion: "permission for shop/ports.Reader = true, want false",
	},
	{
		id: "ignore-empty-tag", file: "internal/packages/tags.go", test: "TestDenyStructTags",
		before: `if _, found := reflect.StructTag(raw).Lookup(key); found {`, after: `if reflect.StructTag(raw).Get(key) != "" {`,
		assertion: "expected four forbidden tags, got",
	},
	{
		id: "narrow-forwarded-input", file: "internal/packages/narrow.go", test: "TestNarrowInterfaces",
		before: `delete(used, info.Uses[n])`, after: `_ = info.Uses[n]`,
		assertion: "expected only direct method selections, got",
	},
	{
		id: "check-returned-interfaces", file: "internal/packages/contracts.go", test: "TestLocalInterfaceContainers",
		before: `if rules.LocalInterfaces && input {`, after: `if rules.LocalInterfaces {`,
		assertion: "expected only container inputs, got",
	},
	{
		id: "ignore-anonymous-interface", file: "internal/packages/contracts.go", test: "TestLocalInterfaceContainers",
		before: "visit(embedded)", after: "_ = embedded",
		assertion: "expected only container inputs, got",
	},
	{
		id: "block-assembly", file: "internal/packages/construction.go", test: "TestConstruction",
		before: `!slices.Contains(allowed, layer)`, after: `!slices.Contains(allowed, target)`,
		assertion: "allowed assembly: &{[cmd/use.go:",
	},
	{
		id: "skip-nested-embedding", file: "internal/packages/contracts.go", test: "TestPromotedContractFields",
		before: `else if f.Embedded() {`, after: `else if f.Embedded() && s == fields {`,
		assertion: "expected only the promoted Record.Text field, got []",
	},
	{
		id: "reuse-baseline-count", file: "internal/baseline/baseline.go", test: "TestCompareOccurrences",
		before: `s.Entries[key]--`, after: `s.Entries[key]++`,
		assertion: "want fresh=",
	},
	{
		id: "ignore-declaration", file: "internal/baseline/baseline.go", test: "TestReplacementIsNew",
		before: `source = strings.Join(lines, "\n")`, after: `source = lines[len(lines)-1]`,
		assertion: "replacement [{forbidigo internal/domain/time.go",
	},
}
