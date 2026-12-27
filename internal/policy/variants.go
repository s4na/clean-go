package policy

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// BuildVariant describes an additional, independent Go build. Tags replace
// the active selection. Cross builds default to pure Go.
type BuildVariant struct {
	GOOS      string   `json:"goos"`
	GOARCH    string   `json:"goarch"`
	Cgo       bool     `json:"cgo,omitzero"`
	BuildTags []string `json:"buildTags,omitempty"`
}

func (v BuildVariant) String() string {
	return fmt.Sprintf("%s/%s cgo=%t tags=[%s]", v.GOOS, v.GOARCH, v.Cgo, strings.Join(v.BuildTags, ","))
}

var platformPattern = regexp.MustCompile(`^[a-z0-9]+$`)

func validateVariants(variants []BuildVariant) error {
	seen := make(map[string]bool)
	for i, v := range variants {
		if !platformPattern.MatchString(v.GOOS) || !platformPattern.MatchString(v.GOARCH) {
			return fmt.Errorf("buildVariants[%d]: specify goos and goarch from go tool dist list", i)
		}
		// Canonicalize tag order for diagnostics and baseline identity.
		slices.Sort(v.BuildTags)
		for j, tag := range v.BuildTags {
			if !tagPattern.MatchString(tag) || (j > 0 && v.BuildTags[j-1] == tag) {
				return fmt.Errorf("buildVariants[%d].buildTags: expected a unique build tag, got %q", i, tag)
			}
		}
		if seen[v.String()] {
			return fmt.Errorf("buildVariants[%d]: duplicate build %s", i, v)
		}
		seen[v.String()] = true
	}
	return nil
}
