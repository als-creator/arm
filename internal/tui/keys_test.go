package tui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestHotkey(t *testing.T) {
	cases := []struct {
		r    rune
		want rune
	}{
		{'r', 'r'}, {'R', 'r'}, {'к', 'r'}, {'К', 'r'},
		{'a', 'a'}, {'ф', 'a'}, {'Ф', 'a'},
		{' ', ' '}, {'*', '*'}, {'-', '-'}, {'?', '?'},
	}
	for _, c := range cases {
		ev := tcell.NewEventKey(tcell.KeyRune, c.r, tcell.ModNone)
		if got := hotkey(ev); got != c.want {
			t.Fatalf("rune %q: got %q want %q", c.r, got, c.want)
		}
	}
	if got := hotkey(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)); got != 0 {
		t.Fatalf("enter should be 0, got %q", got)
	}
}

func TestResolveKeyMapConflicts(t *testing.T) {
	// конфликт: apply получает ту же клавишу, что и test
	m, errs := ResolveKeyMap(map[string]string{"apply": "r"})
	if len(errs) == 0 {
		t.Fatalf("expected conflict error, got map=%v", m)
	}
	if m[ActionApply] != 'a' {
		t.Fatalf("conflicting override must not be applied: %v", m)
	}
}

func TestResolveKeyMapApplyOverride(t *testing.T) {
	m, errs := ResolveKeyMap(map[string]string{"test": "x"})
	if len(errs) != 0 {
		t.Fatalf("unexpected errs: %v", errs)
	}
	if m[ActionTest] != 'x' {
		t.Fatalf("got %v", m)
	}
	if m[ActionApply] != 'a' {
		t.Fatalf("default lost: %v", m)
	}
}

func TestResolveKeyMapInvalid(t *testing.T) {
	_, errs := ResolveKeyMap(map[string]string{"test": "enter"})
	if len(errs) == 0 {
		t.Fatal("expected error")
	}
	_, errs = ResolveKeyMap(map[string]string{"unknown": "x"})
	if len(errs) == 0 {
		t.Fatal("expected unknown action error")
	}
}
