package heading

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseLLMResponse(t *testing.T) {
	jsonText := `[{"line": 1, "level": 1}, {"line": 3, "level": 2}, {"line": 5, "level": 3}]`
	got, err := parseLLMResponse(jsonText, 10, Options{})
	if err != nil {
		t.Fatalf("parseLLMResponse() error = %v", err)
	}
	want := []Heading{
		{Line: 0, Level: 1}, // 1-based → 0-based
		{Line: 2, Level: 2},
		{Line: 4, Level: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseLLMResponse() = %v, want %v", got, want)
	}
}

func TestParseLLMResponse_Empty(t *testing.T) {
	tests := []string{"", "[]", "  "}
	for _, input := range tests {
		got, err := parseLLMResponse(input, 10, Options{})
		if err != nil {
			t.Errorf("parseLLMResponse(%q) error = %v", input, err)
		}
		if got != nil {
			t.Errorf("parseLLMResponse(%q) = %v, want nil", input, got)
		}
	}
}

func TestParseLLMResponse_InvalidJSON(t *testing.T) {
	_, err := parseLLMResponse("not json", 10, Options{})
	if err == nil {
		t.Error("parseLLMResponse() expected error for invalid JSON")
	}
}

func TestParseLLMResponse_OutOfRange(t *testing.T) {
	jsonText := `[{"line": 0, "level": 1}, {"line": 1, "level": 2}, {"line": 100, "level": 3}]`
	got, err := parseLLMResponse(jsonText, 5, Options{})
	if err != nil {
		t.Fatalf("parseLLMResponse() error = %v", err)
	}
	// line 0 is out of range (1-based, so 0 → -1 index)
	// line 100 is out of range (only 5 lines)
	// only line 1 is valid
	want := []Heading{{Line: 0, Level: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseLLMResponse() = %v, want %v", got, want)
	}
}

func TestParseLLMResponse_InvalidLevel(t *testing.T) {
	jsonText := `[{"line": 1, "level": 0}, {"line": 2, "level": 7}, {"line": 3, "level": 2}]`
	got, err := parseLLMResponse(jsonText, 5, Options{})
	if err != nil {
		t.Fatalf("parseLLMResponse() error = %v", err)
	}
	// level 0 and 7 are invalid, only level 2 is valid
	want := []Heading{{Line: 2, Level: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseLLMResponse() = %v, want %v", got, want)
	}
}

func TestParseLLMResponse_LevelOffset(t *testing.T) {
	jsonText := `[{"line": 1, "level": 1}, {"line": 3, "level": 2}]`
	got, err := parseLLMResponse(jsonText, 10, Options{LevelOffset: 1})
	if err != nil {
		t.Fatalf("parseLLMResponse() error = %v", err)
	}
	want := []Heading{
		{Line: 0, Level: 2}, // 1 + offset 1
		{Line: 2, Level: 3}, // 2 + offset 1
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseLLMResponse() = %v, want %v", got, want)
	}
}

func TestBuildPrompt(t *testing.T) {
	lines := []string{"タイトル", "", "セクション"}
	got := buildPrompt(lines)

	// Check line numbering
	if !strings.Contains(got, "1: タイトル") {
		t.Error("buildPrompt() missing line 1")
	}
	if !strings.Contains(got, "2: ") {
		t.Error("buildPrompt() missing line 2")
	}
	if !strings.Contains(got, "3: セクション") {
		t.Error("buildPrompt() missing line 3")
	}

	// Check prompt structure
	if !strings.Contains(got, "見出し") {
		t.Error("buildPrompt() missing heading instruction")
	}
	if !strings.Contains(got, "JSON") {
		t.Error("buildPrompt() missing JSON instruction")
	}
	if !strings.Contains(got, "---") {
		t.Error("buildPrompt() missing document delimiters")
	}
}
