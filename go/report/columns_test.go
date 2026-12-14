package report

import (
	"slices"
	"testing"
)

var all = []string{"alias", "invite_only", "members_visible", "privacy", "restricted"}

func TestSelectColumns(t *testing.T) {
	tests := []struct {
		name    string
		want    string
		expect  []string
		wantErr bool
	}{
		{name: "empty returns all", want: "", expect: all},
		{name: "blank returns all", want: "  ", expect: all},
		{name: "subset keeps given order", want: "restricted,privacy", expect: []string{"restricted", "privacy"}},
		{name: "spaces and empty entries ignored", want: " privacy , ,invite_only ", expect: []string{"privacy", "invite_only"}},
		{name: "list column ignored", want: "list,privacy", expect: []string{"privacy"}},
		{name: "only list column", want: "list,", expect: []string{}},
		{name: "unknown column errors", want: "privacy,archives_visible", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SelectColumns(all, tt.want)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("SelectColumns(%q) = %v, want error", tt.want, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("SelectColumns(%q) unexpected error: %v", tt.want, err)
			}
			if !slices.Equal(got, tt.expect) {
				t.Errorf("SelectColumns(%q) = %v, want %v", tt.want, got, tt.expect)
			}
		})
	}
}

func TestOptionsValidate(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{name: "settings, no columns", opts: Options{Cmd: "settings"}},
		{name: "settings, valid columns and out", opts: Options{Cmd: "settings", Columns: "privacy,restricted", ColumnsSet: true, OutSet: true}},
		{name: "settings, list column accepted", opts: Options{Cmd: "settings", Columns: "list,privacy", ColumnsSet: true}},
		{name: "other cmd, no settings flags", opts: Options{Cmd: "members"}},
		// --columns list, privacy,restricted --out x.csv splits into "list," and a stray argument.
		{name: "space in columns leaves stray argument", opts: Options{Cmd: "settings", Columns: "list,", ColumnsSet: true, Extra: []string{"privacy,restricted", "--out", "x.csv"}}, wantErr: true},
		{name: "unknown column caught before fetching", opts: Options{Cmd: "settings", Columns: "privacy,typo", ColumnsSet: true}, wantErr: true},
		{name: "columns with other cmd", opts: Options{Cmd: "members", Columns: "privacy", ColumnsSet: true}, wantErr: true},
		{name: "out with other cmd", opts: Options{Cmd: "perms", OutSet: true}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.Validate(all)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
