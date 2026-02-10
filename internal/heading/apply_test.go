package heading

import (
	"reflect"
	"testing"
)

func TestApply_Empty(t *testing.T) {
	got := Apply(nil, nil)
	if got != nil {
		t.Errorf("Apply(nil, nil) = %v, want nil", got)
	}
}

func TestApply_NoHeadings(t *testing.T) {
	lines := []string{"line1", "line2", "line3"}
	got := Apply(lines, nil)
	if !reflect.DeepEqual(got, lines) {
		t.Errorf("Apply() = %v, want %v", got, lines)
	}
}

func TestApply_SingleHeading(t *testing.T) {
	lines := []string{"タイトル", "", "本文。"}
	headings := []Heading{{Line: 0, Level: 1}}
	got := Apply(lines, headings)
	want := []string{"# タイトル", "", "本文。"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Apply() = %v, want %v", got, want)
	}
}

func TestApply_MultipleHeadings(t *testing.T) {
	lines := []string{"タイトル", "", "セクション", "", "1) サブ"}
	headings := []Heading{
		{Line: 0, Level: 1},
		{Line: 2, Level: 2},
		{Line: 4, Level: 3},
	}
	got := Apply(lines, headings)
	want := []string{"# タイトル", "", "## セクション", "", "### 1) サブ"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Apply() = %v, want %v", got, want)
	}
}

func TestApply_PreservesLineCount(t *testing.T) {
	lines := []string{"a", "b", "c", "d", "e"}
	headings := []Heading{{Line: 0, Level: 1}, {Line: 2, Level: 2}}
	got := Apply(lines, headings)
	if len(got) != len(lines) {
		t.Errorf("len(Apply()) = %d, want %d", len(got), len(lines))
	}
}

func TestPrefixForLevel(t *testing.T) {
	tests := []struct {
		level int
		want  string
	}{
		{1, "# "},
		{2, "## "},
		{3, "### "},
		{4, "#### "},
		{6, "###### "},
	}
	for _, tt := range tests {
		if got := prefixForLevel(tt.level); got != tt.want {
			t.Errorf("prefixForLevel(%d) = %q, want %q", tt.level, got, tt.want)
		}
	}
}
