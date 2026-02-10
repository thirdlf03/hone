package heading

import (
	"fmt"
	"strings"
)

// FormatFull returns the complete document with headings applied.
func FormatFull(lines []string, headings []Heading) string {
	result := Apply(lines, headings)
	return strings.Join(result, "\n")
}

// FormatDryRun returns a list of headings that would be added.
// Output format: L{n}: "{original text}" → {prefix}{original text}
// Line numbers are 1-based.
func FormatDryRun(lines []string, headings []Heading) string {
	if len(headings) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, h := range headings {
		text := strings.TrimSpace(lines[h.Line])
		prefix := prefixForLevel(h.Level)
		fmt.Fprintf(&sb, "L%d: %q → %s%s\n", h.Line+1, text, prefix, text)
	}
	return sb.String()
}

// FormatDiff returns only the changed lines, showing before and after.
// Output format shows unified-diff-style context for each change.
func FormatDiff(lines []string, headings []Heading) string {
	if len(headings) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, h := range headings {
		original := lines[h.Line]
		prefix := prefixForLevel(h.Level)
		fmt.Fprintf(&sb, "L%d:\n- %s\n+ %s%s\n", h.Line+1, original, prefix, original)
	}
	return sb.String()
}
