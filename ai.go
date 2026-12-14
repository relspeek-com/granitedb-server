package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultAIURL     = "http://localhost:3000"
	defaultAIModel   = "default"
	aiTimeout        = 120 * time.Second
	maxSSELineSize   = 1024 * 1024
	maxErrorBodySize = 4096
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type aiClient struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

func newAIClient() *aiClient {
	baseURL := os.Getenv("AI_BASE_URL")
	if baseURL == "" {
		baseURL = defaultAIURL
	}

	model := os.Getenv("AI_MODEL")
	if model == "" {
		model = defaultAIModel
	}

	return &aiClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  os.Getenv("AI_API_KEY"),
		model:   model,
		client:  &http.Client{Timeout: aiTimeout},
	}
}

// chat sends a user message to the AI service (OpenAI-compatible chat
// completions) together with the composed
// system prompt (rules + skills + schema, see composeSystemPrompt).
// instruction is an optional additional requirement appended to the
// system prompt (e.g. the exact response format).
func (c *aiClient) chat(ctx context.Context, instruction, userMessage string) (string, error) {
	system := composeSystemPrompt()
	if instruction = strings.TrimSpace(instruction); instruction != "" {
		system += "\n\n## Formát odpovědi pro tento dotaz\n\n" + instruction + "\n"
	}

	payload, err := json.Marshal(chatCompletionRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: userMessage},
		},
		Stream: false,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to reach AI service at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode > http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodySize))
		return "", fmt.Errorf("AI service returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	// Some AI service deployments always answer with an SSE stream,
	// even when stream:false is requested.
	if strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		return readSSEContent(resp.Body)
	}

	var result chatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("AI service returned an invalid response: %w", err)
	}

	if result.Error != nil {
		return "", fmt.Errorf("AI service error: %s", result.Error.Message)
	}

	if len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("AI service returned an empty response")
	}

	return result.Choices[0].Message.Content, nil
}

// readSSEContent consumes an OpenAI-compatible SSE stream and concatenates
// the delta.content chunks of all choices.
func readSSEContent(body io.Reader) (string, error) {
	var content strings.Builder
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64*1024), maxSSELineSize)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}

		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}

		for _, choice := range chunk.Choices {
			content.WriteString(choice.Delta.Content)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("failed to read AI service stream: %w", err)
	}

	if strings.TrimSpace(content.String()) == "" {
		return "", fmt.Errorf("AI service returned an empty response")
	}

	return content.String(), nil
}

// extractJSON pulls the JSON object out of the model answer, ignoring code
// fences and any surrounding prose, and repairs the most common LLM JSON
// mistake (trailing commas before closing brackets).
func extractJSON(text string) string {
	text = strings.TrimSpace(text)

	// Strip markdown code fences, if present.
	if i := strings.Index(text, "```"); i >= 0 {
		if j := strings.Index(text[i+3:], "```"); j >= 0 {
			text = strings.TrimSpace(text[i+3 : i+3+j])
		}
	}

	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start >= 0 && end >= start {
		text = text[start : end+1]
	}

	return stripTrailingCommas(text)
}

// stripTrailingCommas removes commas that directly precede a closing
// brace/bracket, ignoring commas inside JSON strings.
func stripTrailingCommas(s string) string {
	var b strings.Builder
	inString := false
	escaped := false

	for i := 0; i < len(s); i++ {
		c := s[i]

		if inString {
			b.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}

		switch c {
		case '"':
			inString = true
			b.WriteByte(c)
		case ',':
			j := i + 1
			for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r') {
				j++
			}
			if j < len(s) && (s[j] == '}' || s[j] == ']') {
				continue // trailing comma before a closing bracket — drop it
			}
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}

	return b.String()
}
