package theme_test

import (
	"testing"

	"github.com/martino-vigiani/tiny/internal/theme"
)

func TestRuneCells(t *testing.T) {
	for want, runes := range map[int]string{
		0: "\x1b\n\u0085\u0300\u200b",
		1: "aé—❯◉○✓✗⚠─│█🛠🛡",
		2: "世한ア🎉🚀🛒🆕🟢🧪🫠✅❌⭐⚡⏳",
	} {
		for _, r := range runes {
			if got := theme.RuneCells(r); got != want {
				t.Errorf("RuneCells(%q, %U) = %d, want %d", r, r, got, want)
			}
		}
	}
}

func TestDrawnCellsSkipsEscapes(t *testing.T) {
	const s = "\x1b[1;36m❯ \x1b[0m世x"
	if got := theme.DrawnCells(s); got != 5 {
		t.Errorf("DrawnCells(string) = %d, want 5", got)
	}
	if got := theme.DrawnCells([]byte(s)); got != 5 {
		t.Errorf("DrawnCells([]byte) = %d, want 5", got)
	}
}
