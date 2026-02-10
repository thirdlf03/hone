package heading

import "strings"

// Apply takes original lines and headings, returns lines with # prefixes added.
// The input text is NOT modified — only # prefixes are prepended.
// Line count is preserved: len(output) == len(input).
func Apply(lines []string, headings []Heading) []string {
	if len(lines) == 0 {
		return nil
	}

	// Build lookup map: line index -> level
	headingMap := make(map[int]int, len(headings))
	for _, h := range headings {
		headingMap[h.Line] = h.Level
	}

	result := make([]string, len(lines))
	for i, line := range lines {
		if level, ok := headingMap[i]; ok {
			result[i] = prefixForLevel(level) + line
		} else {
			result[i] = line
		}
	}
	return result
}

// prefixForLevel returns the # prefix string for a given level.
func prefixForLevel(level int) string {
	return strings.Repeat("#", level) + " "
}
