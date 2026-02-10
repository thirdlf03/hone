package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHoneFlags(t *testing.T) {
	flags := []struct {
		name     string
		defValue string
	}{
		{"out", ""},
		{"mode", "heuristic"},
		{"model", "gemini-3-flash-preview"},
		{"diff", "false"},
		{"dry-run", "false"},
		{"level-offset", "0"},
	}
	for _, f := range flags {
		t.Run(f.name, func(t *testing.T) {
			flag := rootCmd.Flags().Lookup(f.name)
			if flag == nil {
				t.Fatalf("flag %q not found", f.name)
			}
			if flag.DefValue != f.defValue {
				t.Errorf("flag %q default = %q, want %q", f.name, flag.DefValue, f.defValue)
			}
		})
	}
}

func TestHoneShortFlag(t *testing.T) {
	flag := rootCmd.Flags().ShorthandLookup("o")
	if flag == nil {
		t.Fatal("short flag -o not found")
	}
	if flag.Name != "out" {
		t.Errorf("short flag -o maps to %q, want %q", flag.Name, "out")
	}
}

func TestHoneWithStdin(t *testing.T) {
	input := "タイトル\n\nセクション\n本文。\n"

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetIn(strings.NewReader(input))
	defer func() {
		rootCmd.SetOut(nil)
		rootCmd.SetIn(nil)
	}()

	rootCmd.SetArgs([]string{})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "# タイトル") {
		t.Errorf("output missing H1 title, got: %s", output)
	}
	if !strings.Contains(output, "## セクション") {
		t.Errorf("output missing H2 section, got: %s", output)
	}
}

func TestHoneDryRun(t *testing.T) {
	input := "タイトル\n\nセクション\n"

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetIn(strings.NewReader(input))
	defer func() {
		rootCmd.SetOut(nil)
		rootCmd.SetIn(nil)
		// Reset flag
		dryRun = false
	}()

	rootCmd.SetArgs([]string{"--dry-run"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `L1:`) {
		t.Errorf("dry-run output missing L1, got: %s", output)
	}
	if !strings.Contains(output, "# タイトル") {
		t.Errorf("dry-run output missing heading preview, got: %s", output)
	}
}

func TestHoneDiff(t *testing.T) {
	input := "タイトル\n\nセクション\n"

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetIn(strings.NewReader(input))
	defer func() {
		rootCmd.SetOut(nil)
		rootCmd.SetIn(nil)
		showDiff = false
	}()

	rootCmd.SetArgs([]string{"--diff"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "- タイトル") {
		t.Errorf("diff output missing original, got: %s", output)
	}
	if !strings.Contains(output, "+ # タイトル") {
		t.Errorf("diff output missing modified, got: %s", output)
	}
}

func TestHoneWithFile(t *testing.T) {
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "input.md")
	err := os.WriteFile(inputFile, []byte("タイトル\n\nセクション\n"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	defer rootCmd.SetOut(nil)

	rootCmd.SetArgs([]string{inputFile})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "# タイトル") {
		t.Errorf("output missing H1, got: %s", output)
	}
}

func TestHoneOutputFile(t *testing.T) {
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "input.md")
	outputPath := filepath.Join(tmpDir, "output.md")
	err := os.WriteFile(inputFile, []byte("タイトル\n\nセクション\n"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		outputFile = ""
	}()

	rootCmd.SetArgs([]string{"-o", outputPath, inputFile})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.Contains(string(content), "# タイトル") {
		t.Errorf("output file missing H1, got: %s", string(content))
	}
}

func TestHoneEmptyInput(t *testing.T) {
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetIn(strings.NewReader(""))
	defer func() {
		rootCmd.SetOut(nil)
		rootCmd.SetIn(nil)
	}()

	rootCmd.SetArgs([]string{})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	output := buf.String()
	if output != "" {
		t.Errorf("expected empty output, got: %q", output)
	}
}

func TestHoneLLMMode_NoAPIKey(t *testing.T) {
	input := "タイトル\n\nセクション\n"

	// Ensure GEMINI_API_KEY is not set
	origKey := os.Getenv("GEMINI_API_KEY")
	os.Unsetenv("GEMINI_API_KEY")
	defer func() {
		if origKey != "" {
			os.Setenv("GEMINI_API_KEY", origKey)
		}
		rootCmd.SetOut(nil)
		rootCmd.SetIn(nil)
		mode = "heuristic"
	}()

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetIn(strings.NewReader(input))

	rootCmd.SetArgs([]string{"--mode", "llm"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for llm mode without API key")
	}
	if !strings.Contains(err.Error(), "GEMINI_API_KEY") {
		t.Errorf("error should mention GEMINI_API_KEY, got: %v", err)
	}
}

func TestHoneInvalidMode(t *testing.T) {
	input := "タイトル\n"

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetIn(strings.NewReader(input))
	defer func() {
		rootCmd.SetOut(nil)
		rootCmd.SetIn(nil)
		mode = "heuristic"
	}()

	rootCmd.SetArgs([]string{"--mode", "invalid"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for invalid mode")
	}
	if !strings.Contains(err.Error(), "unsupported mode") {
		t.Errorf("error should mention unsupported mode, got: %v", err)
	}
}

func TestHoneLevelOffset(t *testing.T) {
	input := "タイトル\n\nセクション\n"

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetIn(strings.NewReader(input))
	defer func() {
		rootCmd.SetOut(nil)
		rootCmd.SetIn(nil)
		levelOffset = 0
	}()

	rootCmd.SetArgs([]string{"--level-offset", "1"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "## タイトル") {
		t.Errorf("output missing H2 title (offset 1), got: %s", output)
	}
	if !strings.Contains(output, "### セクション") {
		t.Errorf("output missing H3 section (offset 1), got: %s", output)
	}
}
