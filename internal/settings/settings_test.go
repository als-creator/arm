package settings

import "testing"

func TestSaveThemeEnabledDefault(t *testing.T) {
	var s Settings
	if !s.SaveThemeEnabled() {
		t.Fatal("default should be true")
	}
	off := false
	s.SaveTheme = &off
	if s.SaveThemeEnabled() {
		t.Fatal("expected false")
	}
}
