package ui

import (
	"fmt"
	"strings"

	"github.com/toddmoy/herd/internal/git"
)

// RenderPlain renders tab-separated output for piping. No headers, no color.
func RenderPlain(repos []git.RepoInfo) string {
	var b strings.Builder
	for _, r := range repos {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", r.Name, r.Branch, r.StatusLabel(), r.SyncStatus())
	}
	return b.String()
}
