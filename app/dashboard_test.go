package app

import (
	"strings"
	"testing"
)

func TestCapLines(t *testing.T) {
	in := []string{"a", "b", "c", "d", "e"}
	if got := capLines(in, 10); len(got) != 5 {
		t.Fatalf("fits: got %d lines", len(got))
	}
	got := capLines(in, 3)
	if len(got) != 3 || got[1] != "b" || !strings.Contains(got[2], "3 more") {
		t.Fatalf("capped: %q", got)
	}
	if got := capLines(in, -4); len(got) != 3 {
		t.Fatalf("min 3: got %d lines", len(got))
	}
}
