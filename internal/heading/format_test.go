package heading

import (
	"strings"
	"testing"
)

func TestFormatFull(t *testing.T) {
	lines := []string{"タイトル", "", "セクション", "本文。"}
	headings := []Heading{
		{Line: 0, Level: 1},
		{Line: 2, Level: 2},
	}
	got := FormatFull(lines, headings)
	want := "# タイトル\n\n## セクション\n本文。"
	if got != want {
		t.Errorf("FormatFull() = %q, want %q", got, want)
	}
}

func TestFormatFull_NoHeadings(t *testing.T) {
	lines := []string{"line1", "line2"}
	got := FormatFull(lines, nil)
	want := "line1\nline2"
	if got != want {
		t.Errorf("FormatFull() = %q, want %q", got, want)
	}
}

func TestFormatDryRun(t *testing.T) {
	lines := []string{"タイトル", "", "セクション"}
	headings := []Heading{
		{Line: 0, Level: 1},
		{Line: 2, Level: 2},
	}
	got := FormatDryRun(lines, headings)

	if !strings.Contains(got, `L1: "タイトル" → # タイトル`) {
		t.Errorf("FormatDryRun() missing title line, got: %s", got)
	}
	if !strings.Contains(got, `L3: "セクション" → ## セクション`) {
		t.Errorf("FormatDryRun() missing section line, got: %s", got)
	}
}

func TestFormatDryRun_NoHeadings(t *testing.T) {
	got := FormatDryRun(nil, nil)
	if got != "" {
		t.Errorf("FormatDryRun(nil) = %q, want empty", got)
	}
}

func TestFormatDiff(t *testing.T) {
	lines := []string{"タイトル", "", "セクション"}
	headings := []Heading{
		{Line: 0, Level: 1},
		{Line: 2, Level: 2},
	}
	got := FormatDiff(lines, headings)

	if !strings.Contains(got, "L1:") {
		t.Errorf("FormatDiff() missing L1, got: %s", got)
	}
	if !strings.Contains(got, "- タイトル") {
		t.Errorf("FormatDiff() missing original, got: %s", got)
	}
	if !strings.Contains(got, "+ # タイトル") {
		t.Errorf("FormatDiff() missing modified, got: %s", got)
	}
}

func TestFormatDiff_NoHeadings(t *testing.T) {
	got := FormatDiff(nil, nil)
	if got != "" {
		t.Errorf("FormatDiff(nil) = %q, want empty", got)
	}
}
