// Package report holds helpers for shaping the CSV reports written by the CLI.
package report

import (
	"fmt"
	"slices"
	"strings"
)

// ListColumn is the first column of every settings report: the group name. It is always
// written, so naming it in --columns is accepted and ignored.
const ListColumn = "list"

// SelectColumns returns the subset of all named in the comma-separated want list, in the order given.
// An empty want returns all unchanged. Empty entries and ListColumn are skipped. An unknown column
// name is an error listing the available keys.
func SelectColumns(all []string, want string) ([]string, error) {
	if strings.TrimSpace(want) == "" {
		return all, nil
	}
	selected := make([]string, 0)
	for _, name := range strings.Split(want, ",") {
		name = strings.TrimSpace(name)
		if name == "" || name == ListColumn {
			continue
		}
		if !slices.Contains(all, name) {
			return nil, fmt.Errorf("unknown column %q; available columns: %s", name, strings.Join(all, ", "))
		}
		selected = append(selected, name)
	}
	return selected, nil
}

// Options holds the command-line values checked before the CLI contacts groups.io.
type Options struct {
	Cmd        string   // value of --cmd
	Columns    string   // value of --columns
	ColumnsSet bool     // --columns was given
	OutSet     bool     // --out was given
	Extra      []string // arguments left over after flag parsing
}

// Validate reports mistakes in the command line that would otherwise only show up after a long
// run, or be silently ignored. knownColumns are the settings keys --columns may name.
func (o Options) Validate(knownColumns []string) error {
	if len(o.Extra) > 0 {
		return fmt.Errorf("unexpected argument(s) %q: flag parsing stopped here, so any flags after them were ignored; "+
			"flag values must not contain spaces (write --columns a,b not --columns a, b)", o.Extra)
	}
	if o.Cmd != "settings" && (o.ColumnsSet || o.OutSet) {
		return fmt.Errorf("--columns and --out only apply to --cmd settings, not --cmd %s", o.Cmd)
	}
	if o.Cmd == "settings" {
		if _, err := SelectColumns(knownColumns, o.Columns); err != nil {
			return err
		}
	}
	return nil
}
