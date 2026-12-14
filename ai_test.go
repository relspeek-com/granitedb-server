package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/relspeek-com/granitedb-server/dto"
)

func newAIServer(t *testing.T, mockContent string) *Server {
	t.Helper()

	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method %s", r.Method)
		}

		if r.URL.Path != "/api/v1/chat/completions" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}

		var body chatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("invalid request body: %v", err)
		}

		if body.Stream || len(body.Messages) != 2 {
			t.Errorf("unexpected messages: %+v", body.Messages)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(chatCompletionResponse{
			Choices: []struct {
				Message chatMessage `json:"message"`
			}{
				{Message: chatMessage{Role: "assistant", Content: mockContent}},
			},
		})
	}))
	t.Cleanup(mock.Close)

	s := NewServer(nil, 0)
	s.ai = &aiClient{baseURL: mock.URL, client: &http.Client{}}

	return s
}

func newAIRequest(t *testing.T, body string, method string) *http.Request {
	t.Helper()

	req := httptest.NewRequest(method, "/ai", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	return req
}

func TestHandleAIOk(t *testing.T) {
	s := newAIServer(t, "```json\n{\"type\":\"match\",\"pattern\":[{\"type\":\"pattern\",\"nodes\":[{\"label\":\"Person\",\"bind\":\"person\"}]}]}\n```")

	rec := httptest.NewRecorder()
	s.handleAI(rec, newAIRequest(t, `{"message":"Find all people"}`, http.MethodPost))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var q dto.Query
	if err := json.Unmarshal(rec.Body.Bytes(), &q); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}

	if q.Type != "match" {
		t.Errorf("expected type match, got %s", q.Type)
	}
}

func TestHandleAIMissingMessage(t *testing.T) {
	s := newAIServer(t, "{}")

	rec := httptest.NewRecorder()
	s.handleAI(rec, newAIRequest(t, `{}`, http.MethodPost))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestHandleAIWrongMethod(t *testing.T) {
	s := newAIServer(t, "{}")

	rec := httptest.NewRecorder()
	s.handleAI(rec, newAIRequest(t, "", http.MethodGet))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestHandleAIInvalidJSON(t *testing.T) {
	s := newAIServer(t, "sorry, I cannot answer")

	rec := httptest.NewRecorder()
	s.handleAI(rec, newAIRequest(t, `{"message":"Find all people"}`, http.MethodPost))

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected status %d, got %d", http.StatusBadGateway, rec.Code)
	}
}

func TestHandleAIInvalidQuery(t *testing.T) {
	s := newAIServer(t, `{"type":"bogus"}`)

	rec := httptest.NewRecorder()
	s.handleAI(rec, newAIRequest(t, `{"message":"Find all people"}`, http.MethodPost))

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected status %d, got %d", http.StatusBadGateway, rec.Code)
	}
}

func TestExtractJSONTrailingComma(t *testing.T) {
	raw := "Zde je dotaz:\n```json\n{\"type\":\"match\",\"pattern\":[{\"type\":\"pattern\",\"nodes\":[{\"label\":\"Person\",\"bind\":\"p\"}],},]}\n```"

	cleaned := extractJSON(raw)

	var q dto.Query
	if err := json.Unmarshal([]byte(cleaned), &q); err != nil {
		t.Fatalf("extracted JSON is not valid: %v (got %q)", err, cleaned)
	}

	if q.Type != "match" {
		t.Errorf("expected type match, got %s", q.Type)
	}
}

func TestExtractJSONKeepsCommasInStrings(t *testing.T) {
	raw := `{"type":"match","pattern":[{"type":"pattern","nodes":[{"label":"Name","value":"a, } b,] c"}]}]}`

	cleaned := extractJSON(raw)

	var q struct {
		Pattern []struct {
			Nodes []struct {
				Value string `json:"value"`
			} `json:"nodes"`
		} `json:"pattern"`
	}
	if err := json.Unmarshal([]byte(cleaned), &q); err != nil {
		t.Fatalf("extracted JSON is not valid: %v (got %q)", err, cleaned)
	}

	if got := q.Pattern[0].Nodes[0].Value; got != "a, } b,] c" {
		t.Errorf("string value was corrupted: %q", got)
	}
}
