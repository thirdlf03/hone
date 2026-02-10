package heading

// Heading represents a detected heading to be applied.
type Heading struct {
	Line  int // 0-based line index
	Level int // heading level (1-6)
}

// Options configures the heading detection.
type Options struct {
	LevelOffset int // offset to add to all heading levels
}

type state int

const (
	stateStart          state = iota
	stateSectionScan
	stateSubsectionScan
)

// DefaultMaxLineLength is the threshold for a heading candidate.
const DefaultMaxLineLength = 60
