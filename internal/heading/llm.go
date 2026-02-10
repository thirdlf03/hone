package heading

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

// DetectWithLLM sends the document to a Gemini model and returns headings.
// The model returns a JSON array of {line, level} pairs.
// Line numbers in the response are 1-based; converted to 0-based internally.
func DetectWithLLM(ctx context.Context, lines []string, opts Options, model, apiKey string) ([]Heading, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("creating genai client: %w", err)
	}

	prompt := buildPrompt(lines)
	schema := &genai.Schema{
		Type: genai.TypeArray,
		Items: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"line":  {Type: genai.TypeInteger},
				"level": {Type: genai.TypeInteger},
			},
			Required: []string{"line", "level"},
		},
	}

	config := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseSchema:   schema,
	}

	result, err := client.Models.GenerateContent(ctx, model, genai.Text(prompt), config)
	if err != nil {
		return nil, fmt.Errorf("generating content: %w", err)
	}

	return parseLLMResponse(result.Text(), len(lines), opts)
}

type llmHeading struct {
	Line  int `json:"line"`
	Level int `json:"level"`
}

// parseLLMResponse parses the LLM JSON response into Heading structs.
// lineCount is used to validate line numbers are within range.
func parseLLMResponse(jsonText string, lineCount int, opts Options) ([]Heading, error) {
	jsonText = strings.TrimSpace(jsonText)
	if jsonText == "" || jsonText == "[]" {
		return nil, nil
	}

	var raw []llmHeading
	if err := json.Unmarshal([]byte(jsonText), &raw); err != nil {
		return nil, fmt.Errorf("parsing LLM response: %w", err)
	}

	var headings []Heading
	for _, h := range raw {
		// LLM returns 1-based line numbers; convert to 0-based
		lineIdx := h.Line - 1
		if lineIdx < 0 || lineIdx >= lineCount {
			continue // skip out-of-range lines
		}
		if h.Level < 1 || h.Level > 6 {
			continue // skip invalid levels
		}
		headings = append(headings, Heading{
			Line:  lineIdx,
			Level: h.Level + opts.LevelOffset,
		})
	}

	return headings, nil
}

// buildPrompt constructs the prompt with line-numbered document content.
func buildPrompt(lines []string) string {
	var sb strings.Builder
	sb.WriteString(`以下のドキュメントの各行を分析し、Markdown の見出し (#) をまだ持っていない行のうち、見出しを付けるべき行を特定してください。

ルール:
- 見出しとは、セクションの開始を示す短いタイトル行のことです
- 既に # で始まる行は絶対に含めないでください（二重付与の防止）
- コードブロック（` + "```" + ` や ~~~ で囲まれた範囲）内の行は絶対に含めないでください
- 本文（説明文や長い文章）、リスト項目（- や * で始まる行）、JSON/YAML は見出しではありません
- 「N) 〜」パターン（例: "1) POST /v1/tasks"）はサブセクション見出し（Level 3）として扱ってください
- Level 1: ドキュメント全体のタイトル（通常1つだけ）
- Level 2: 主要セクション
- Level 3: サブセクション（N) パターンを含む）

JSON 配列で返してください（見出しを付ける行のみ）:
[{"line": 行番号, "level": 見出しレベル}]

ドキュメント:
---
`)
	for i, line := range lines {
		fmt.Fprintf(&sb, "%d: %s\n", i+1, line)
	}
	sb.WriteString("---\n")

	return sb.String()
}
