package groupsclient

import (
	"slices"
	"testing"
)

func TestSettingsKeys(t *testing.T) {
	keys := SettingsKeys()
	if !slices.IsSorted(keys) {
		t.Errorf("SettingsKeys() not sorted: %v", keys)
	}
	for _, want := range []string{"privacy", "restricted", "invite_only", "members_visible", "perms"} {
		if !slices.Contains(keys, want) {
			t.Errorf("SettingsKeys() missing %q", want)
		}
	}
}
