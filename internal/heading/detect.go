package heading

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var numberedSubsectionRe = regexp.MustCompile(`^\d+\)\s`)

// IsCodeFence returns true if the line is a code fence (``` or ~~~).
func IsCodeFence(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
}

// IsBlankLine returns true if the line is empty or whitespace-only.
func IsBlankLine(line string) bool {
	return strings.TrimSpace(line) == ""
}

// IsFrontmatterDelimiter returns true if the line is exactly "---".
func IsFrontmatterDelimiter(line string) bool {
	return strings.TrimSpace(line) == "---"
}

// IsShort returns true if the line has <= maxLen runes.
func IsShort(line string, maxLen int) bool {
	return utf8.RuneCountInString(line) <= maxLen
}

// HasBodyTextSuffix returns true if the line ends with sentence-ending punctuation.
func HasBodyTextSuffix(line string) bool {
	trimmed := strings.TrimRight(line, " \t")
	if trimmed == "" {
		return false
	}
	for _, suffix := range []string{"。", ".", "、", ","} {
		if strings.HasSuffix(trimmed, suffix) {
			return true
		}
	}
	return false
}

// IsListItem returns true if the line starts with a standard Markdown list marker.
// N) patterns are NOT list items (they are numbered subsections).
func IsListItem(line string) bool {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ ") {
		return true
	}
	// Match "1. " style numbered lists (standard Markdown)
	matched, _ := regexp.MatchString(`^\d+\.\s`, trimmed)
	return matched
}

// IsTableRow returns true if the line contains | (table row indicator).
func IsTableRow(line string) bool {
	return strings.Contains(line, "|")
}

// IsIndented returns true if the line starts with spaces or tabs.
func IsIndented(line string) bool {
	if line == "" {
		return false
	}
	return line[0] == ' ' || line[0] == '\t'
}

// IsJSONOrYAMLLike returns true if the line looks like JSON or YAML.
func IsJSONOrYAMLLike(line string) bool {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "}") {
		return true
	}
	matched, _ := regexp.MatchString(`^"[^"]+"\s*:`, trimmed)
	return matched
}

// HasExistingHeading returns true if the line already starts with #.
func HasExistingHeading(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, "#")
}

// IsNumberedSubsection returns true if the line matches N) pattern.
func IsNumberedSubsection(line string) bool {
	trimmed := strings.TrimSpace(line)
	return numberedSubsectionRe.MatchString(trimmed)
}

// HasExplanatoryColon returns true if the line has ": " followed by explanation text,
// unless it starts with known heading prefixes like "追加機能:".
func HasExplanatoryColon(line string) bool {
	trimmed := strings.TrimSpace(line)

	// Special prefix patterns that ARE headings despite having ":"
	specialPrefixes := []string{"追加機能:"}
	for _, prefix := range specialPrefixes {
		if strings.HasPrefix(trimmed, prefix) {
			return false
		}
	}

	idx := strings.Index(trimmed, ": ")
	if idx > 0 && idx < len(trimmed)-2 {
		return true
	}

	return false
}

// IsHeadingCandidate checks all conditions for a line to be a heading candidate.
func IsHeadingCandidate(line string, precededByBlank bool, inCodeBlock bool) bool {
	if inCodeBlock {
		return false
	}
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	if !IsShort(trimmed, DefaultMaxLineLength) {
		return false
	}
	if !precededByBlank {
		return false
	}
	if HasExistingHeading(trimmed) {
		return false
	}
	if IsListItem(trimmed) {
		return false
	}
	if IsTableRow(trimmed) {
		return false
	}
	if IsIndented(line) {
		return false
	}
	if IsJSONOrYAMLLike(trimmed) {
		return false
	}
	if HasBodyTextSuffix(trimmed) {
		return false
	}
	if HasExplanatoryColon(trimmed) {
		return false
	}
	return true
}
