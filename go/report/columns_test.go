package report

import (
	"slices"
	"testing"
)

func TestSelectColumns(t *testing.T) {
	all := []string{"alias", "invite_only", "members_visible", "privacy", "restricted"}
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
