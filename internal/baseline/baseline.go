// Package baseline compares diagnostics as a multiset of fingerprints.
package baseline

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"slices"
	"strings"
)

// Issue excludes line numbers and columns. For a dependency violation, File
// is empty and Detail contains the full path. For a lint finding, File is
// module-relative, Detail is the message, and Source identifies the site.
type Issue struct {
	Rule, File, Detail, Source string
}

const version = 1

type snapshot struct {
	Version int            `json:"version"`
	Module  string         `json:"module"`
	Entries map[string]int `json:"entries"`
}

func validModule(module string) bool {
	return module != "." && fs.ValidPath(module) && !strings.ContainsAny(module, "\\: \t\r\n")
}

func (i Issue) fingerprint(module string) (string, error) {
	if strings.TrimSpace(i.Rule) == "" || strings.TrimSpace(i.Detail) == "" {
		return "", errors.New("missing rule or diagnostic")
	}
	var source string
	if i.File != "" {
		if i.File == "." || !fs.ValidPath(i.File) || strings.ContainsAny(i.File, `\:`) {
			return "", errors.New("expected a module-relative filename")
		}
		// Keep whitespace inside literals, e.g. "a  b" and "a b".
		lines := strings.Split(i.Source, "\n")
		for n := range lines {
			lines[n] = strings.TrimSpace(lines[n])
		}
		source = strings.Join(lines, "\n")
	}

	// Encode field boundaries unambiguously, including quotes and newlines.
	key, err := json.Marshal([5]string{module, i.Rule, i.File, i.Detail, source})
	if err != nil {
		return "", errors.New("invalid UTF-8 in diagnostic")
	}
	sum := sha256.Sum256(key)
	return hex.EncodeToString(sum[:]), nil
}

// Encode produces a stable JSON file without persisting code or messages.
func Encode(module string, issues []Issue) ([]byte, error) {
	if !validModule(module) {
		return nil, errors.New("invalid module")
	}
	s := snapshot{Version: version, Module: module, Entries: make(map[string]int)}
	for n, issue := range issues {
		key, err := issue.fingerprint(module)
		if err != nil {
			return nil, fmt.Errorf("issue %d: %w", n, err)
		}
		s.Entries[key]++
	}
	data, err := json.Marshal(s, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func (s snapshot) validate(module string) (int, error) {
	if s.Version != version {
		return 0, fmt.Errorf("expected baseline version %d", version)
	}
	if !validModule(module) || s.Module != module {
		return 0, fmt.Errorf("expected baseline for module %q", module)
	}
	if s.Entries == nil {
		return 0, errors.New("baseline requires an entries object")
	}
	total := 0
	for _, key := range slices.Sorted(maps.Keys(s.Entries)) {
		count := s.Entries[key]
		if len(key) != 2*sha256.Size || strings.ToLower(key) != key {
			return 0, errors.New("expected a lowercase SHA-256 fingerprint in entries")
		}
		if _, err := hex.DecodeString(key); err != nil {
			return 0, errors.New("expected a hexadecimal fingerprint in entries")
		}
		if count <= 0 || count > math.MaxInt-total {
			return 0, errors.New("invalid count in baseline entries")
		}
		total += count
	}
	return total, nil
}

// Compare returns the zero-based indices of new findings in input order,
// and the number of baseline findings no longer observed.
func Compare(module string, data []byte, issues []Issue) (fresh []int, resolved int, err error) {
	var s snapshot
	if err := json.Unmarshal(data, &s, json.RejectUnknownMembers(true)); err != nil {
		return nil, 0, fmt.Errorf("invalid baseline: %w", err)
	}
	resolved, err = s.validate(module)
	if err != nil {
		return nil, 0, err
	}
	for n, issue := range issues {
		key, err := issue.fingerprint(module)
		if err != nil {
			return nil, 0, fmt.Errorf("issue %d: %w", n, err)
		}
		if s.Entries[key] == 0 {
			fresh = append(fresh, n)
			continue
		}
		s.Entries[key]--
		resolved--
	}
	return fresh, resolved, nil
}
