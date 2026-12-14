package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/relspeek-com/granitedb-server/dto"

	"github.com/relspeek-com/granitedb"
	"github.com/relspeek-com/granitedb/graph"
	"github.com/relspeek-com/granitedb/query"
)

//go:embed openapi.yaml swagger.html prompts ui
var documentation embed.FS

type Port int

type Server struct {
	port    Port
	mux     *http.ServeMux
	session *granitedb.Session
	cursors *cursorManager
	ai      *aiClient
}

func NewServer(session *granitedb.Session, port Port) *Server {
	s := &Server{
		port:    port,
		session: session,
		cursors: newCursorManager(),
		ai:      newAIClient(),
	}

	s.mux = http.NewServeMux()
	s.mux.HandleFunc("/query/", s.handleQuery)
	s.mux.HandleFunc("/query", s.handleQuery)
	s.mux.HandleFunc("/mermaid", s.handleMermaidQuery)
	s.mux.HandleFunc("/mutate", s.handleMutation)
	s.mux.HandleFunc("/labels", s.handleLabels)
	s.mux.HandleFunc("/ai", s.handleAI)
	s.mux.HandleFunc("/openapi.yaml", s.handleOpenAPI)
	s.mux.HandleFunc("/swagger", s.handleSwagger)
	s.mux.HandleFunc("/swagger/", s.handleSwagger)
	s.mux.HandleFunc("/ui", s.handleUIRoot)
	s.mux.HandleFunc("/ui/", s.handleUI)

	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			s.cursors.reapExpired()
		}
	}()

	return s
}

func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	data, err := documentation.ReadFile("openapi.yaml")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, _ = w.Write(data)
}

func (s *Server) handleSwagger(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path == "/swagger" {
		http.Redirect(w, r, r.URL.Path+"/", http.StatusPermanentRedirect)
		return
	}

	if r.URL.Path == "/swagger/openapi.yaml" {
		s.handleOpenAPI(w, r)
		return
	}

	if r.URL.Path != "/swagger/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data, err := documentation.ReadFile("swagger.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, _ = w.Write(data)
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	cursorID := strings.TrimPrefix(r.URL.Path, "/query/")
	if r.URL.Path == "/query" || r.URL.Path == "/query/" {
		cursorID = ""
	}

	if cursorID == "" {
		s.handlePrepareQuery(w, r)
		return
	}

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if cursorID == "" || strings.Contains(cursorID, "/") {
		http.Error(w, "missing cursor ID in the path", http.StatusBadRequest)
		return
	}

	limit := defaultQueryBatchSize
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil {
			http.Error(w, "limit must be an integer", http.StatusBadRequest)
			return
		}
		limit = parsedLimit
	}

	if limit < 1 || limit > maxQueryBatchSize {
		http.Error(w, fmt.Sprintf("limit must be between 1 and %d", maxQueryBatchSize), http.StatusBadRequest)
		return
	}

	cursor, ok := s.cursors.acquire(cursorID)
	if !ok {
		http.Error(w, "cursor not found or expired", http.StatusNotFound)
		return
	}

	defer s.cursors.release(cursor)

	rows := make([]dto.Binding, 0, limit)
	batchRows := make([]graph.Binding, 0, limit)
	done := false

	rollback := func() {
		if len(batchRows) == 0 {
			return
		}

		pending := make([]graph.Binding, 0, len(batchRows)+len(cursor.pending))
		pending = append(pending, batchRows...)
		pending = append(pending, cursor.pending...)

		cursor.pending = pending
		cursor.offset -= len(batchRows)
		batchRows = nil
	}

	readRow := func() (graph.Binding, bool, error) {
		select {
		case row, ok := <-cursor.rows:
			if err := r.Context().Err(); err != nil && ok {
				cursor.pending = append([]graph.Binding{row}, cursor.pending...)
				return nil, false, err
			}

			return row, ok, nil

		case <-r.Context().Done():
			return nil, false, r.Context().Err()
		}
	}

	for len(rows) < limit {
		var row graph.Binding

		if len(cursor.pending) > 0 {
			row = cursor.pending[0]
			cursor.pending = cursor.pending[1:]
		} else {
			var open bool
			var err error

			row, open, err = readRow()
			if err != nil {
				rollback()
				return
			}

			if !open {
				done = true
				break
			}
		}

		serialized, err := dto.SerializeBinding(row)
		if err != nil {
			s.cursors.remove(cursorID, cursor, true)
			http.Error(w, dto.SErrAt(fmt.Sprintf(".rows#%d", cursor.offset), err).Error(), http.StatusInternalServerError)
			return
		}

		rows = append(rows, serialized)
		batchRows = append(batchRows, row)
		cursor.offset++
	}

	if !done && len(rows) == limit {
		// One-row lookahead lets the response mark the final batch accurately.
		row, open, err := readRow()

		if err != nil {
			rollback()
			return
		}

		if !open {
			done = true
		} else {
			cursor.pending = append(cursor.pending, row)
		}
	}

	w.Header().Set("Content-Type", "application/json")

	payload, err := json.Marshal(struct {
		Rows []dto.Binding `json:"rows"`
		End  bool          `json:"end"`
	}{
		Rows: rows,
		End:  done,
	})

	if err != nil {
		rollback()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	payload = append(payload, '\n')
	if _, err := w.Write(payload); err != nil {
		rollback()
		return
	}

	batchRows = nil
	if done {
		s.cursors.remove(cursorID, cursor, false)
	}
}

func (s *Server) handleMermaidQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var q dto.Query
	err := json.NewDecoder(r.Body).Decode(&q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query, err := q.Create()
	if err != nil {
		http.Error(w, dto.CErrAt(".query", err).Error(), http.StatusBadRequest)
		return
	}

	relation, err := s.session.Query(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	mermaid, err := granitedb.RenderRelationMermaid(relation)
	if err != nil {
		go drainRows(relation.Bindings.Rows)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/vnd.mermaid")

	_, err = w.Write([]byte(mermaid))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// aiQuery asks the model for a query and parses it. On an unparsable or
// invalid model answer it logs the raw content and retries once (the model
// output is non-deterministic and small JSON slips happen).
func (s *Server) aiQuery(ctx context.Context, message string) (dto.Query, error) {
	var lastErr error

	for attempt := 1; attempt <= 2; attempt++ {
		content, err := s.ai.chat(ctx, aiOutputInstruction, message)
		if err != nil {
			return dto.Query{}, err
		}

		var q dto.Query
		if err := json.Unmarshal([]byte(extractJSON(content)), &q); err != nil {
			log.Printf("AI returned invalid JSON (attempt %d, message %q): %s", attempt, message, content)
			lastErr = fmt.Errorf("AI response is not a valid query: %s", err)
			continue
		}

		if _, err := q.Create(); err != nil {
			log.Printf("AI returned an invalid query (attempt %d, message %q): %s", attempt, message, content)
			lastErr = fmt.Errorf("AI response is not a valid query: %s", dto.CErrAt(".query", err).Error())
			continue
		}

		return q, nil
	}

	if lastErr == nil {
		lastErr = errors.New("AI did not return a valid query")
	}

	return dto.Query{}, lastErr
}

func (s *Server) handleAI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Message) == "" {
		http.Error(w, "message is required", http.StatusBadRequest)
		return
	}

	q, err := s.aiQuery(r.Context(), req.Message)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(q); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// aiOutputInstruction is appended to the system prompt to pin the
// response format: a single valid JSON query object and nothing else.
const aiOutputInstruction = "Odpověz přesně jedním validním JSON objektem (query) — bez dalšího textu, Markdownu či kódových oplocenek."

var (
	aiPromptOnce sync.Once
	aiPromptText string
)

// composeSystemPrompt builds the AI system prompt from the embedded
// prompts/ directory (rules + skills + schema). It is built once and cached.
func composeSystemPrompt() string {
	aiPromptOnce.Do(func() {
		var b strings.Builder
		b.WriteString("# GraniteDB — systémový prompt (rules + skills + schema)\n\n")
		b.WriteString("Dotaz přelož z přirozeného jazyka na JSON query podle níže uvedených pravidel.\n\n")

		addDir := func(dir string) error {
			entries, err := documentation.ReadDir(dir)
			if err != nil {
				return err
			}

			for _, entry := range entries {
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
					continue
				}

				data, err := documentation.ReadFile(dir + "/" + entry.Name())
				if err != nil {
					return err
				}

				b.Write(data)
				b.WriteString("\n\n---\n\n")
			}

			return nil
		}

		if err := addDir("prompts/rules"); err != nil {
			return
		}

		if err := addDir("prompts/skills"); err != nil {
			return
		}

		schema, err := documentation.ReadFile("prompts/schema.md")
		if err != nil {
			return
		}

		b.Write(schema)
		aiPromptText = b.String()
	})

	return aiPromptText
}

func (s *Server) handlePrepareQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var q dto.Query
	err := json.NewDecoder(r.Body).Decode(&q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query, err := q.Create()
	if err != nil {
		http.Error(w, dto.CErrAt(".query", err).Error(), http.StatusBadRequest)
		return
	}

	relation, err := s.session.Query(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	pattern, err := dto.SerializePattern(relation.Pattern)
	if err != nil {
		go drainRows(relation.Bindings.Rows)
		http.Error(w, dto.SErrAt(".pattern", err).Error(), http.StatusInternalServerError)
		return
	}

	schema, err := dto.SerializeSchema(relation.Bindings.Schema)
	if err != nil {
		go drainRows(relation.Bindings.Rows)
		http.Error(w, dto.SErrAt(".schema", err).Error(), http.StatusInternalServerError)
		return
	}

	cursorID, err := s.cursors.add(relation.Bindings.Rows)
	if err != nil {
		go drainRows(relation.Bindings.Rows)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(struct {
		Cursor  string      `json:"cursor"`
		Pattern dto.Pattern `json:"pattern"`
		Schema  dto.Schema  `json:"schema"`
	}{
		Cursor:  cursorID,
		Pattern: pattern,
		Schema:  schema,
	}); err != nil {
		s.cursors.discard(cursorID, true)
	}
}

func (s *Server) handleMutation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var m dto.Mutation
	err := json.NewDecoder(r.Body).Decode(&m)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mutation, err := m.Create()
	if err != nil {
		http.Error(w, dto.CErrAt(".mutation", err).Error(), http.StatusBadRequest)
		return
	}
	result, err := s.session.Mutate(mutation)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	serialized, err := dto.SerializeMutationResult(result)
	if err != nil {
		http.Error(w, dto.SErrAt(".mutation_result", err).Error(), http.StatusInternalServerError)
		return
	}
	err = json.NewEncoder(w).Encode(serialized)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
}

func (s *Server) handleLabels(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.handleListLabels(w)
		return
	}

	if r.Method != http.MethodPut && r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	type NodeLabel struct {
		Name      string `json:"name"`
		ValueType string `json:"type"`
	}

	var l struct {
		Nodes []NodeLabel `json:"nodes"`
		Edges []string    `json:"edges"`
	}

	err := json.NewDecoder(r.Body).Decode(&l)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodPut {
		for _, node := range l.Nodes {
			var valueType query.ValueType
			switch node.ValueType {
			case "string":
				valueType = query.TypeString
			case "int":
				valueType = query.TypeInt64
			case "float":
				valueType = query.TypeFloat64
			case "bool":
				valueType = query.TypeBool
			}

			if err := s.session.RegisterNodeLabel(node.Name, valueType); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		for _, edge := range l.Edges {
			if err := s.session.RegisterEdgeLabel(edge); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	} else {
		for _, node := range l.Nodes {
			if err := s.session.UnregisterNodeLabel(node.Name); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		for _, edge := range l.Edges {
			if err := s.session.UnregisterEdgeLabel(edge); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
}

// handleListLabels returns the labels registered in the store (GET /labels).
func (s *Server) handleListLabels(w http.ResponseWriter) {
	schema, err := s.session.Schema()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	varType := func(t query.ValueType) string {
		switch t {
		case query.TypeString:
			return "string"
		case query.TypeInt64:
			return "int"
		case query.TypeFloat64:
			return "float"
		case query.TypeBool:
			return "bool"
		}
		return "unknown"
	}

	type nodeLabel struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}

	nodes := make([]nodeLabel, 0, len(schema.NodeLabels))
	for name, valueType := range schema.NodeLabels {
		nodes = append(nodes, nodeLabel{Name: string(name), Type: varType(valueType)})
	}

	edges := make([]string, 0, len(schema.EdgeLabels))
	for label := range schema.EdgeLabels {
		edges = append(edges, string(label))
	}

	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
	sort.Strings(edges)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(struct {
		Nodes []nodeLabel `json:"nodes"`
		Edges []string    `json:"edges"`
	}{Nodes: nodes, Edges: edges}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

var uiContentTypes = map[string]string{
	".html": "text/html; charset=utf-8",
	".css":  "text/css; charset=utf-8",
	".js":   "application/javascript; charset=utf-8",
	".json": "application/json; charset=utf-8",
	".svg":  "image/svg+xml",
	".png":  "image/png",
}

// handleUIRoot redirects /ui to /ui/ so the index page resolves.
func (s *Server) handleUIRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/ui" {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/ui/", http.StatusPermanentRedirect)
}

// handleUI serves the embedded graph-viewer UI under /ui/.
func (s *Server) handleUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	rel := strings.TrimPrefix(r.URL.Path, "/ui/")
	if r.URL.Path == "/ui/" {
		rel = "index.html"
	}
	rel = strings.TrimPrefix(rel, "/")

	if rel == "" || strings.Contains(rel, "..") || strings.Contains(r.URL.Path, "\x00") {
		http.NotFound(w, r)
		return
	}

	data, err := documentation.ReadFile("ui/" + rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	sum := sha256.Sum256(data)
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	if r.Header.Get("If-None-Match") == etag {
		w.Header().Set("ETag", etag)
		w.WriteHeader(http.StatusNotModified)
		return
	}

	if ct, ok := uiContentTypes[strings.ToLower(ext(rel))]; ok {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "no-cache")

	_, _ = w.Write(data)
}

// ext returns the file extension (with dot) without scanning backwards
// through multiple dots incorrectly.
func ext(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '/' {
			return ""
		}
		if name[i] == '.' {
			return name[i:]
		}
	}
	return ""
}

func (s *Server) Serve() error {
	return http.ListenAndServe(fmt.Sprintf(":%d", s.port), s.mux)
}

func (s *Server) Mux() *http.ServeMux {
	return s.mux
}
