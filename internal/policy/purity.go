package policy

import (
	"slices"
	"strings"
)

// Only accept known standard functions. A typo in an identifier would
// otherwise compile into a valid forbidigo rule that never matches.
var sideEffects = map[string][]string{
	"time": {"After", "AfterFunc", "NewTicker", "NewTimer", "Now", "Since", "Sleep", "Tick", "Until"},
	"math/rand": {
		"ExpFloat64", "Float32", "Float64", "Int", "Int31", "Int31n", "Int63", "Int63n",
		"Intn", "NormFloat64", "Perm", "Read", "Seed", "Shuffle", "Uint32", "Uint64",
	},
	"math/rand/v2": {
		"ExpFloat64", "Float32", "Float64", "Int", "Int32", "Int32N", "Int64", "Int64N", "IntN",
		"N", "NormFloat64", "Perm", "Shuffle", "Uint", "Uint32", "Uint32N", "Uint64", "Uint64N", "UintN",
	},
	"crypto/rand": {"Int", "Prime", "Read", "Text"},
	"os": {
		"Clearenv", "Environ", "ExpandEnv", "Getenv", "LookupEnv", "Setenv", "Unsetenv",
		"Chdir", "Chmod", "Chown", "Chtimes", "CopyFS", "Create", "CreateTemp", "DirFS", "Getwd",
		"Lchown", "Link", "Lstat", "Mkdir", "MkdirAll", "MkdirTemp", "Open", "OpenFile", "OpenInRoot",
		"OpenRoot", "ReadDir", "ReadFile", "Readlink", "Remove", "RemoveAll", "Rename", "Stat",
		"Symlink", "TempDir", "Truncate", "UserCacheDir", "UserConfigDir", "UserHomeDir", "WriteFile",
	},
	"io/ioutil": {"ReadDir", "ReadFile", "TempDir", "TempFile", "WriteFile"},
}

func knownFunction(id string) bool {
	pkg, name, _ := strings.Cut(id, ".")
	return slices.Contains(sideEffects[pkg], name)
}
