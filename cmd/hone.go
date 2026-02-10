package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/thirdlf03/hone/internal/apperrors"
	"github.com/thirdlf03/hone/internal/heading"
)

var (
	outputFile  string
	mode        string
	model       string
	showDiff    bool
	dryRun      bool
	levelOffset int
)

func init() {
	rootCmd.Long = `hone adds # heading structure to Markdown files that lack headings.
It detects heading candidates using heuristic rules and assigns appropriate
heading levels (H1 for title, H2 for sections, H3 for subsections).

Input text is never modified — only # prefixes are added.`

	rootCmd.RunE = runHone
	rootCmd.Args = cobra.MaximumNArgs(1)

	rootCmd.Flags().StringVarP(&outputFile, "out", "o", "", "output file (default: stdout)")
	rootCmd.Flags().StringVar(&mode, "mode", "heuristic", "detection mode (heuristic or llm)")
	rootCmd.Flags().StringVar(&model, "model", "gemini-3-flash-preview", "LLM model (for llm mode)")
	rootCmd.Flags().BoolVar(&showDiff, "diff", false, "show diff only (do not apply)")
	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "show heading list only (do not apply)")
	rootCmd.Flags().IntVar(&levelOffset, "level-offset", 0, "heading level offset")
}

func runHone(cmd *cobra.Command, args []string) error {
	log := GetLogger().WithComponent("hone")

	// Determine input source
	var reader io.Reader
	if len(args) == 1 {
		f, err := os.Open(args[0])
		if err != nil {
			return apperrors.Wrap("hone.open", err)
		}
		defer f.Close()
		reader = f
		log.Debug("reading from file", "file", args[0])
	} else {
		reader = cmd.InOrStdin()
		log.Debug("reading from stdin")
	}

	// Read lines
	lines, err := readLines(reader)
	if err != nil {
		return apperrors.Wrap("hone.read", err)
	}

	// Detect headings
	opts := heading.Options{LevelOffset: levelOffset}
	var headings []heading.Heading
	switch mode {
	case "heuristic":
		headings = heading.Detect(lines, opts)
	case "llm":
		apiKey := os.Getenv("GEMINI_API_KEY")
		if apiKey == "" {
			return apperrors.New("hone.llm", apperrors.ErrInvalidInput,
				"GEMINI_API_KEY environment variable is required for llm mode")
		}
		var llmErr error
		headings, llmErr = heading.DetectWithLLM(cmd.Context(), lines, opts, model, apiKey)
		if llmErr != nil {
			return apperrors.Wrap("hone.llm", llmErr)
		}
	default:
		return apperrors.New("hone.mode", apperrors.ErrInvalidInput,
			fmt.Sprintf("unsupported mode: %s", mode))
	}
	log.Debug("headings detected", "count", len(headings))

	// Format output
	var output string
	switch {
	case dryRun:
		output = heading.FormatDryRun(lines, headings)
	case showDiff:
		output = heading.FormatDiff(lines, headings)
	default:
		output = heading.FormatFull(lines, headings)
		if !strings.HasSuffix(output, "\n") && output != "" {
			output += "\n"
		}
	}

	// Write output
	if outputFile != "" {
		if err := os.WriteFile(outputFile, []byte(output), 0644); err != nil {
			return apperrors.Wrap("hone.write", err)
		}
		log.Info("output written", "file", outputFile)
	} else {
		fmt.Fprint(cmd.OutOrStdout(), output)
	}

	return nil
}

func readLines(r io.Reader) ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}
