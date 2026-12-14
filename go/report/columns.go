// Package report holds helpers for shaping the CSV reports written by the CLI.
package report

import (
	"fmt"
	"slices"
	"strings"
)

// SelectColumns returns the subset of all named in the comma-separated want list, in the order given.
// An empty want returns all unchanged. An unknown column name is an error listing the available keys.
func SelectColumns(all []string, want string) ([]string, error) {
	if strings.TrimSpace(want) == "" {
		return all, nil
	}
	selected := make([]string, 0)
	for _, name := range strings.Split(want, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !slices.Contains(all, name) {
			return nil, fmt.Errorf("unknown column %q; available columns: %s", name, strings.Join(all, ", "))
		}
		selected = append(selected, name)
	}
	return selected, nil
}
