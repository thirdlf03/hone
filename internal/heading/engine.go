package heading

// Detect analyzes lines and returns headings to add.
// Lines that already have # headings are skipped.
// Returns a slice of Heading indicating which lines should receive heading prefixes.
func Detect(lines []string, opts Options) []Heading {
	if len(lines) == 0 {
		return nil
	}

	var headings []Heading
	currentState := stateStart
	inCodeBlock := false
	inFrontmatter := false
	prevLineWasHeading := false

	for i, line := range lines {
		// Track code fences
		if IsCodeFence(line) {
			if !inFrontmatter {
				inCodeBlock = !inCodeBlock
			}
			prevLineWasHeading = false
			continue
		}
		if inCodeBlock {
			continue
		}

		// Track frontmatter (only at file start)
		if i == 0 && IsFrontmatterDelimiter(line) {
			inFrontmatter = true
			continue
		}
		if inFrontmatter {
			if IsFrontmatterDelimiter(line) {
				inFrontmatter = false
			}
			continue
		}

		// Skip blank lines
		if IsBlankLine(line) {
			continue
		}
		// Existing headings: preserve but advance state machine
		if HasExistingHeading(line) {
			if currentState == stateStart {
				currentState = stateSectionScan
			}
			prevLineWasHeading = true
			continue
		}

		// Determine context: preceded by blank line, file start, or heading
		precededByBlank := (i == 0) || IsBlankLine(lines[i-1]) || prevLineWasHeading

		// Check if this line is a heading candidate
		candidate := IsHeadingCandidate(line, precededByBlank, false)
		if !candidate {
			prevLineWasHeading = false
			continue
		}

		// State machine transitions
		switch currentState {
		case stateStart:
			level := 1 + opts.LevelOffset
			headings = append(headings, Heading{Line: i, Level: level})
			currentState = stateSectionScan

		case stateSectionScan:
			if IsNumberedSubsection(line) {
				level := 3 + opts.LevelOffset
				headings = append(headings, Heading{Line: i, Level: level})
				currentState = stateSubsectionScan
			} else {
				level := 2 + opts.LevelOffset
				headings = append(headings, Heading{Line: i, Level: level})
				currentState = stateSubsectionScan
			}

		case stateSubsectionScan:
			if IsNumberedSubsection(line) {
				level := 3 + opts.LevelOffset
				headings = append(headings, Heading{Line: i, Level: level})
			} else {
				level := 2 + opts.LevelOffset
				headings = append(headings, Heading{Line: i, Level: level})
				currentState = stateSectionScan
			}
		}
		prevLineWasHeading = true
	}

	return headings
}
