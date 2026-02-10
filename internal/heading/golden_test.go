package heading

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// loadGoldenInput reads the input.md for a testdata case and splits into lines.
func loadGoldenInput(tb testing.TB, name string) []string {
	tb.Helper()
	inputBytes, err := os.ReadFile(filepath.Join("testdata", name, "input.md"))
	if err != nil {
		tb.Fatal(err)
	}
	input := string(inputBytes)
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

// goldenDirs returns all testdata subdirectory names.
func goldenDirs(tb testing.TB) []string {
	tb.Helper()
	entries, err := os.ReadDir("testdata")
	if err != nil {
		tb.Fatal(err)
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry.Name())
		}
	}
	return dirs
}

func TestGolden(t *testing.T) {
	for _, name := range goldenDirs(t) {
		t.Run(name, func(t *testing.T) {
			lines := loadGoldenInput(t, name)

			expectedBytes, err := os.ReadFile(filepath.Join("testdata", name, "expected.md"))
			if err != nil {
				t.Fatal(err)
			}
			expected := string(expectedBytes)

			headings := Detect(lines, Options{})
			result := FormatFull(lines, headings)

			// Normalize: remove trailing newline for comparison
			result = strings.TrimRight(result, "\n")
			expected = strings.TrimRight(expected, "\n")

			if result != expected {
				t.Errorf("golden test %q failed\n--- got ---\n%s\n--- want ---\n%s", name, result, expected)
			}
		})
	}
}

// --- Heuristic benchmarks ---

func BenchmarkHeuristic(b *testing.B) {
	for _, name := range goldenDirs(b) {
		b.Run(name, func(b *testing.B) {
			lines := loadGoldenInput(b, name)
			opts := Options{}
			b.ResetTimer()
			for b.Loop() {
				headings := Detect(lines, opts)
				FormatFull(lines, headings)
			}
		})
	}
}

// --- LLM benchmarks ---

func BenchmarkLLMBuildPrompt(b *testing.B) {
	for _, name := range goldenDirs(b) {
		b.Run(name, func(b *testing.B) {
			lines := loadGoldenInput(b, name)
			b.ResetTimer()
			for b.Loop() {
				buildPrompt(lines)
			}
		})
	}
}

func BenchmarkLLMParseResponse(b *testing.B) {
	for _, name := range goldenDirs(b) {
		b.Run(name, func(b *testing.B) {
			lines := loadGoldenInput(b, name)
			// Build a realistic JSON response from heuristic results
			headings := Detect(lines, Options{})
			var resp []llmHeading
			for _, h := range headings {
				resp = append(resp, llmHeading{Line: h.Line + 1, Level: h.Level})
			}
			jsonBytes, _ := json.Marshal(resp)
			jsonText := string(jsonBytes)
			lineCount := len(lines)
			opts := Options{}
			b.ResetTimer()
			for b.Loop() {
				_, _ = parseLLMResponse(jsonText, lineCount, opts)
			}
		})
	}
}

func BenchmarkLLMDetect(b *testing.B) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		b.Skip("GEMINI_API_KEY not set")
	}
	model := "gemini-3-flash-preview"
	if m := os.Getenv("BENCH_LLM_MODEL"); m != "" {
		model = m
	}
	for _, name := range goldenDirs(b) {
		b.Run(name, func(b *testing.B) {
			lines := loadGoldenInput(b, name)
			if len(lines) == 0 {
				b.Skip("empty input")
			}
			opts := Options{}
			ctx := context.Background()
			b.ResetTimer()
			for b.Loop() {
				_, _ = DetectWithLLM(ctx, lines, opts, model, apiKey)
			}
		})
	}
}
