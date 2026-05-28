// Package slug converts arbitrary strings to safe filename components and
// resolves filename collisions in a target directory.
package slug

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const maxLen = 80

// Make returns a lowercase, hyphen-separated slug of s, truncated to 80 chars.
// Returns "untitled" if the result would be empty.
func Make(s string) string {
	var b strings.Builder
	prevHyphen := true // suppress leading hyphens
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevHyphen = false
		default:
			if !prevHyphen {
				b.WriteByte('-')
				prevHyphen = true
			}
		}
		if b.Len() >= maxLen {
			break
		}
	}
	out := strings.TrimRight(b.String(), "-")
	if out == "" {
		return "untitled"
	}
	if len(out) > maxLen {
		out = out[:maxLen]
	}
	return out
}

// UniquePath returns dir/base+ext, or dir/base-N+ext if a file already exists,
// where N is the smallest integer >= 1 that produces a non-existent path.
func UniquePath(dir, base, ext string) (string, error) {
	candidate := filepath.Join(dir, base+ext)
	for i := 1; ; i++ {
		_, err := os.Stat(candidate)
		if os.IsNotExist(err) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
		candidate = filepath.Join(dir, fmt.Sprintf("%s-%d%s", base, i, ext))
		if i > 10000 {
			return "", fmt.Errorf("slug: too many collisions for %q", base)
		}
	}
}
