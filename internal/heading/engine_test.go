package heading

import (
	"reflect"
	"testing"
)

func TestDetect_EmptyInput(t *testing.T) {
	got := Detect(nil, Options{})
	if got != nil {
		t.Errorf("Detect(nil) = %v, want nil", got)
	}
}

func TestDetect_SingleLine(t *testing.T) {
	lines := []string{"タイトル"}
	got := Detect(lines, Options{})
	want := []Heading{{Line: 0, Level: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

func TestDetect_BasicDocument(t *testing.T) {
	lines := []string{
		"ドキュメントタイトル",
		"",
		"セクション1",
		"本文がここに入ります。",
		"",
		"セクション2",
		"別の本文です。",
	}
	got := Detect(lines, Options{})
	want := []Heading{
		{Line: 0, Level: 1},
		{Line: 2, Level: 2},
		{Line: 5, Level: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

func TestDetect_NumberedSubsections(t *testing.T) {
	lines := []string{
		"タイトル",
		"",
		"機能要件",
		"",
		"1) POST /v1/tasks",
		"タスクを作成する。",
		"",
		"2) GET /v1/tasks",
		"タスク一覧を取得する。",
	}
	got := Detect(lines, Options{})
	want := []Heading{
		{Line: 0, Level: 1},
		{Line: 2, Level: 2},
		{Line: 4, Level: 3},
		{Line: 7, Level: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

func TestDetect_CodeBlockSkip(t *testing.T) {
	lines := []string{
		"タイトル",
		"",
		"```",
		"短い行",
		"```",
		"",
		"セクション",
	}
	got := Detect(lines, Options{})
	want := []Heading{
		{Line: 0, Level: 1},
		{Line: 6, Level: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

func TestDetect_ExistingHeadings(t *testing.T) {
	lines := []string{
		"# 既存タイトル",
		"",
		"セクション",
		"本文。",
	}
	got := Detect(lines, Options{})
	want := []Heading{
		{Line: 2, Level: 2}, // existing H1 advances state, so new candidates get H2
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

func TestDetect_AllHeaded(t *testing.T) {
	lines := []string{
		"# Title",
		"",
		"## Section",
		"Body text.",
	}
	got := Detect(lines, Options{})
	if len(got) != 0 {
		t.Errorf("Detect() = %v, want empty", got)
	}
}

func TestDetect_LevelOffset(t *testing.T) {
	lines := []string{
		"タイトル",
		"",
		"セクション",
		"",
		"1) サブセクション",
	}
	got := Detect(lines, Options{LevelOffset: 1})
	want := []Heading{
		{Line: 0, Level: 2},
		{Line: 2, Level: 3},
		{Line: 4, Level: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

func TestDetect_Frontmatter(t *testing.T) {
	lines := []string{
		"---",
		"title: test",
		"---",
		"",
		"タイトル",
		"",
		"セクション",
	}
	got := Detect(lines, Options{})
	want := []Heading{
		{Line: 4, Level: 1},
		{Line: 6, Level: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

func TestDetect_ListItemsNotHeadings(t *testing.T) {
	lines := []string{
		"タイトル",
		"",
		"- アイテム1",
		"- アイテム2",
		"",
		"セクション",
	}
	got := Detect(lines, Options{})
	want := []Heading{
		{Line: 0, Level: 1},
		{Line: 5, Level: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

func TestDetect_SectionAfterSubsections(t *testing.T) {
	lines := []string{
		"タイトル",
		"",
		"セクション1",
		"",
		"1) サブ1",
		"本文。",
		"",
		"2) サブ2",
		"本文。",
		"",
		"セクション2",
		"本文。",
	}
	got := Detect(lines, Options{})
	want := []Heading{
		{Line: 0, Level: 1},
		{Line: 2, Level: 2},
		{Line: 4, Level: 3},
		{Line: 7, Level: 3},
		{Line: 10, Level: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

func TestDetect_SpecialPrefixHeading(t *testing.T) {
	lines := []string{
		"タイトル",
		"",
		"追加機能: ラベル管理（Label）",
		"ラベルの管理を行う。",
	}
	got := Detect(lines, Options{})
	want := []Heading{
		{Line: 0, Level: 1},
		{Line: 2, Level: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect() = %v, want %v", got, want)
	}
}

// Property test: line count is preserved
func TestProperty_LineCountPreserved(t *testing.T) {
	testCases := [][]string{
		{"タイトル", "", "セクション", "本文。"},
		{},
		{"single"},
		{"# Already", "", "## Headed"},
		{"```", "code", "```"},
	}
	for _, lines := range testCases {
		headings := Detect(lines, Options{})
		result := Apply(lines, headings)
		if len(result) != len(lines) {
			t.Errorf("line count changed: input=%d, output=%d", len(lines), len(result))
		}
	}
}

// Property test: existing headings are unchanged
func TestProperty_ExistingHeadingsUnchanged(t *testing.T) {
	lines := []string{
		"# Title",
		"",
		"## Section",
		"Body text.",
		"",
		"新しいセクション",
	}
	headings := Detect(lines, Options{})
	result := Apply(lines, headings)
	for i, line := range lines {
		if HasExistingHeading(line) && result[i] != line {
			t.Errorf("existing heading changed at line %d: %q -> %q", i, line, result[i])
		}
	}
}

// Property test: code block content is unchanged
func TestProperty_CodeBlockUnchanged(t *testing.T) {
	lines := []string{
		"タイトル",
		"",
		"```",
		"短い行",
		"見出しっぽい",
		"```",
		"",
		"セクション",
	}
	headings := Detect(lines, Options{})
	result := Apply(lines, headings)
	// lines 3 and 4 are inside code block, should be unchanged
	for _, i := range []int{3, 4} {
		if result[i] != lines[i] {
			t.Errorf("code block content changed at line %d: %q -> %q", i, lines[i], result[i])
		}
	}
}
