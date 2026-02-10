package heading

import "testing"

func TestIsCodeFence(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"```", true},
		{"```go", true},
		{"~~~", true},
		{"~~~markdown", true},
		{"text", false},
		{"", false},
		{"``", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := IsCodeFence(tt.line); got != tt.want {
				t.Errorf("IsCodeFence(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestIsBlankLine(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"", true},
		{"  ", true},
		{"\t", true},
		{"text", false},
		{" a ", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := IsBlankLine(tt.line); got != tt.want {
				t.Errorf("IsBlankLine(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestIsFrontmatterDelimiter(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"---", true},
		{"--- ", true},
		{"----", false},
		{"text", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := IsFrontmatterDelimiter(tt.line); got != tt.want {
				t.Errorf("IsFrontmatterDelimiter(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestIsShort(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		maxLen int
		want   bool
	}{
		{"short", "hello", 60, true},
		{"exact", "abc", 3, true},
		{"too long", "abcd", 3, false},
		{"japanese", "背景", 60, true},
		{"empty", "", 60, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsShort(tt.line, tt.maxLen); got != tt.want {
				t.Errorf("IsShort(%q, %d) = %v, want %v", tt.line, tt.maxLen, got, tt.want)
			}
		})
	}
}

func TestHasBodyTextSuffix(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"文末。", true},
		{"end.", true},
		{"途中、", true},
		{"end,", true},
		{"背景", false},
		{"title", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := HasBodyTextSuffix(tt.line); got != tt.want {
				t.Errorf("HasBodyTextSuffix(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestIsListItem(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"- item", true},
		{"* item", true},
		{"+ item", true},
		{"1. item", true},
		{"10. item", true},
		{"1) POST /v1/tasks", false}, // N) is NOT a list item
		{"背景", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := IsListItem(tt.line); got != tt.want {
				t.Errorf("IsListItem(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestIsTableRow(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"| col1 | col2 |", true},
		{"|---|---|", true},
		{"no table", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := IsTableRow(tt.line); got != tt.want {
				t.Errorf("IsTableRow(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestIsIndented(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"  indented", true},
		{"\tindented", true},
		{"not indented", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := IsIndented(tt.line); got != tt.want {
				t.Errorf("IsIndented(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestIsJSONOrYAMLLike(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{`{"key": "value"}`, true},
		{`}`, true},
		{`"name": "test"`, true},
		{"背景", false},
		{"normal text", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := IsJSONOrYAMLLike(tt.line); got != tt.want {
				t.Errorf("IsJSONOrYAMLLike(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestHasExistingHeading(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"# Title", true},
		{"## Section", true},
		{"### Sub", true},
		{"Not a heading", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := HasExistingHeading(tt.line); got != tt.want {
				t.Errorf("HasExistingHeading(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestIsNumberedSubsection(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"1) POST /v1/tasks", true},
		{"2) GET /v1/tasks", true},
		{"10) DELETE /v1/tasks/:id", true},
		{"1. numbered list", false},
		{"a) lettered", false},
		{"背景", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := IsNumberedSubsection(tt.line); got != tt.want {
				t.Errorf("IsNumberedSubsection(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestHasExplanatoryColon(t *testing.T) {
	tests := []struct {
		name string
		line string
		want bool
	}{
		{"explanatory", "目的: タスク作成", true},
		{"special prefix", "追加機能: ラベル管理（Label）", false},
		{"no colon", "背景", false},
		{"colon at end", "title:", false},
		{"colon with space only", ": ", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasExplanatoryColon(tt.line); got != tt.want {
				t.Errorf("HasExplanatoryColon(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestIsHeadingCandidate(t *testing.T) {
	tests := []struct {
		name            string
		line            string
		precededByBlank bool
		inCodeBlock     bool
		want            bool
	}{
		{"short title after blank", "背景", true, false, true},
		{"not preceded by blank", "背景", false, false, false},
		{"in code block", "背景", true, true, false},
		{"too long line", "これは非常に長い行でありヒューリスティックの閾値を超えるべきテキストですこれは六十文字を超えるべき行です。", true, false, false},
		{"list item", "- 背景", true, false, false},
		{"table row", "| col1 | col2 |", true, false, false},
		{"indented", "  背景", true, false, false},
		{"ends with period", "This is a sentence.", true, false, false},
		{"existing heading", "## 背景", true, false, false},
		{"numbered subsection", "1) POST /v1/tasks", true, false, true},
		{"explanatory colon", "目的: タスク作成", true, false, false},
		{"special prefix heading", "追加機能: ラベル管理（Label）", true, false, true},
		{"blank line", "", true, false, false},
		{"json like", `{"key": "val"}`, true, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsHeadingCandidate(tt.line, tt.precededByBlank, tt.inCodeBlock); got != tt.want {
				t.Errorf("IsHeadingCandidate(%q, %v, %v) = %v, want %v",
					tt.line, tt.precededByBlank, tt.inCodeBlock, got, tt.want)
			}
		})
	}
}
