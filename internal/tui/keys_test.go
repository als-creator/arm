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
