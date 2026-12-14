//go:build ignore

// seed_big.go — populates GraniteDB with exactly 10,000 nodes and 1,000,000 edges.
//
// Budget:
//
//	Nodes (10,000): 9,914 Person (person-00001..person-09914) + 10 Name +
//	10 Surname + 5 City + 5 Job + 5 Company + 5 Skill + 46 BirthYear (int,
//	1960–2005).
//	Edges (1,000,000): for each person i = 0..9913 — name, surname,
//	lives_in, works_as, works_at, born_in, has_skill (7 × 9,914 = 69,398);
//	located_in Company->City (5); friends 930,597 = clique of the first 1360
//	people (all pairs i<j = 924,120) + cross edges for a = 0..6476
//	(person[a%1360] -> person[1360+a] = 6,477).
//
// Flow:
//  1. PUT /labels — schema registration (same as in the original seed_people.sh)
//  2. WIPE: PUT /mutate delete+detach for all 8 node labels
//  3. PUT /mutate insert #1: all 10,000 nodes + first ~20,000 edges
//  4. remaining edges in chunks of ~20,000 (~51 requests in total)
//  5. self-verify via POST /query (exact node and edge counts per label)
//
// Usage:
//
//	go run seed_big.go                          # http://localhost:8080, wipe
//	go run seed_big.go -base-url http://h:8080 -wipe=false -chunk-size=50000
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	personCount = 9914
	yearStart   = 1960
	yearCount   = 46
	cliqueSize  = 1360
	crossCount  = 6477

	expectedNodes = 10000
	expectedEdges = 1000000
)

var (
	firstNames = []string{"John", "Peter", "Mary", "Jane", "Charles", "Paula", "Walter", "Anna", "Thomas", "Eva"}
	lastNames  = []string{"Smith", "Johnson", "Brown", "Taylor", "Anderson", "Thomas", "Jackson", "White", "Harris", "Clark"}
	cities     = []string{"New York", "Los Angeles", "Chicago", "Houston", "Phoenix"}
	jobs       = []string{"Teacher", "Programmer", "Doctor", "Cook", "Architect"}
	companies  = []string{"School", "TechCorp", "Hospital", "Restaurant", "Studio"}
	skills     = []string{"Chess", "Guitar", "Cooking", "Writing", "Sport"}
)

// --- JSON DTO (shape matches server.go / seed_people.sh) ---------------------

type nodeRef struct {
	Label string `json:"label"`
	Value any    `json:"value"`
}

type graphEdge struct {
	From  nodeRef `json:"from"`
	Label string  `json:"label"`
	To    nodeRef `json:"to"`
}

type insertBody struct {
	Type    string `json:"type"`
	Pattern struct {
		Type  string      `json:"type"`
		Nodes []nodeRef   `json:"nodes,omitempty"`
		Edges []graphEdge `json:"edges"`
	} `json:"pattern"`
}

type deleteBody struct {
	Type    string   `json:"type"`
	Detach  bool     `json:"detach"`
	Targets []string `json:"targets"`
	Source  struct {
		Type    string           `json:"type"`
		Pattern []map[string]any `json:"pattern"`
	} `json:"source"`
}

type mutationResult struct {
	NodesCreated int64 `json:"nodes_created"`
	NodesDeleted int64 `json:"nodes_deleted"`
	EdgesCreated int64 `json:"edges_created"`
	EdgesDeleted int64 `json:"edges_deleted"`
}

// --- data generation -----------------------------------------------------------

func personID(i int) string {
	return fmt.Sprintf("person-%05d", i+1)
}

func generateNodes() []nodeRef {
	nodes := make([]nodeRef, 0, expectedNodes)
	for i := 0; i < personCount; i++ {
		nodes = append(nodes, nodeRef{"Person", personID(i)})
	}
	for _, n := range firstNames {
		nodes = append(nodes, nodeRef{"Name", n})
	}
	for _, l := range lastNames {
		nodes = append(nodes, nodeRef{"Surname", l})
	}
	for _, c := range cities {
		nodes = append(nodes, nodeRef{"City", c})
	}
	for _, j := range jobs {
		nodes = append(nodes, nodeRef{"Job", j})
	}
	for _, c := range companies {
		nodes = append(nodes, nodeRef{"Company", c})
	}
	for _, s := range skills {
		nodes = append(nodes, nodeRef{"Skill", s})
	}
	for y := 0; y < yearCount; y++ {
		nodes = append(nodes, nodeRef{"BirthYear", yearStart + y})
	}
	return nodes
}

func generateEdges() []graphEdge {
	edges := make([]graphEdge, 0, expectedEdges)
	add := func(from nodeRef, label string, to nodeRef) {
		edges = append(edges, graphEdge{From: from, Label: label, To: to})
	}

	// person attributes — order: name, surname, lives_in, works_as, works_at,
	// born_in, has_skill (spec §3)
	for i := 0; i < personCount; i++ {
		p := nodeRef{"Person", personID(i)}
		add(p, "name", nodeRef{"Name", firstNames[i%10]})
		add(p, "surname", nodeRef{"Surname", lastNames[(i/10)%10]})
		add(p, "lives_in", nodeRef{"City", cities[i%5]})
		add(p, "works_as", nodeRef{"Job", jobs[(i/5)%5]})
		add(p, "works_at", nodeRef{"Company", companies[(i*2)%5]})
		add(p, "born_in", nodeRef{"BirthYear", yearStart + i%46})
		add(p, "has_skill", nodeRef{"Skill", skills[i%5]})
	}

	// company locations (multi-hop Person → Company → City)
	for c := range companies {
		add(nodeRef{"Company", companies[c]}, "located_in", nodeRef{"City", cities[(c+1)%5]})
	}

	// friendships: clique of the first 1360 people (all pairs i<j)
	for i := 0; i < cliqueSize; i++ {
		for j := i + 1; j < cliqueSize; j++ {
			add(nodeRef{"Person", personID(i)}, "friends", nodeRef{"Person", personID(j)})
		}
	}
	// cross edges: person[a%1360] -> person[1360+a], a = 0..6476
	for a := 0; a < crossCount; a++ {
		add(nodeRef{"Person", personID(a % cliqueSize)}, "friends", nodeRef{"Person", personID(cliqueSize + a)})
	}

	return edges
}

// --- HTTP helpers -----------------------------------------------------------

func sendJSON(method, url string, body any) (int, []byte, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequest(method, url, bytes.NewReader(payload))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return resp.StatusCode, data, err
}

func putAndParse(client *http.Client, base, path string, body any, label string) mutationResult {
	status, data, err := sendJSON(http.MethodPut, base+path, body)
	if err != nil {
		fatal("%s: request failed: %v", label, err)
	}
	if status < 200 || status > 299 {
		fatal("%s: PUT %s returned HTTP %d: %s", label, path, status, truncate(data, 500))
	}
	var res mutationResult
	if err := json.Unmarshal(data, &res); err != nil {
		fatal("%s: unparseable response: %v\n%s", label, err, truncate(data, 500))
	}
	return res
}

// countRows counts the rows of a query via cursor (POST /query + GET /query/{id}).
func countRows(client *http.Client, base string, pattern []map[string]any) int64 {
	status, data, err := sendJSON(http.MethodPost, base+"/query", map[string]any{"type": "match", "pattern": pattern})
	if err != nil {
		fatal("verify: POST /query failed: %v", err)
	}
	if status < 200 || status > 299 {
		fatal("verify: POST /query returned HTTP %d: %s", status, truncate(data, 500))
	}
	var q struct {
		Cursor string `json:"cursor"`
	}
	if err := json.Unmarshal(data, &q); err != nil {
		fatal("verify: unparseable /query response: %v\n%s", err, truncate(data, 500))
	}

	var total int64
	for {
		status, data, err := clientGet(client, base+"/query/"+q.Cursor+"?limit=1000")
		if err != nil {
			fatal("verify: GET cursor failed: %v", err)
		}
		if status < 200 || status > 299 {
			fatal("verify: GET /query/%s returned HTTP %d: %s", q.Cursor, status, truncate(data, 300))
		}
		var page struct {
			Rows []json.RawMessage `json:"rows"`
			End  bool              `json:"end"`
		}
		if err := json.Unmarshal(data, &page); err != nil {
			fatal("verify: unparseable page: %v\n%s", err, truncate(data, 300))
		}
		total += int64(len(page.Rows))
		if page.End {
			return total
		}
	}
}

func clientGet(client *http.Client, url string) (int, []byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return resp.StatusCode, data, err
}

func truncate(data []byte, n int) string {
	if len(data) <= n {
		return string(data)
	}
	return string(data[:n]) + "…"
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", args...)
	os.Exit(1)
}

// --- verify ------------------------------------------------------------------

func nodePattern(label string) []map[string]any {
	return []map[string]any{{"type": "pattern", "nodes": []map[string]any{{"label": label, "bind": "n"}}}}
}

func edgePattern(label string) []map[string]any {
	return []map[string]any{{"type": "pattern", "edges": []map[string]any{
		{"from": map[string]any{"label": ""}, "label": label, "to": map[string]any{"label": ""}},
	}}}
}

func mark(ok bool) string {
	if ok {
		return "✓"
	}
	return "✗"
}

func verify(client *http.Client, base string) (nodes, edges int64) {
	nodeExpected := map[string]int64{
		"Person": personCount, "Name": 10, "Surname": 10, "City": 5,
		"Job": 5, "Company": 5, "Skill": 5, "BirthYear": 46,
	}
	failed := false
	for _, label := range []string{"Person", "Name", "Surname", "City", "Job", "Company", "Skill", "BirthYear"} {
		got := countRows(client, base, nodePattern(label))
		ok := got == nodeExpected[label]
		if !ok {
			failed = true
		}
		fmt.Printf("  nodes %-10s: %6d / %6d %s\n", label, got, nodeExpected[label], mark(ok))
		nodes += got
	}

	edgeExpected := map[string]int64{
		"name": personCount, "surname": personCount, "lives_in": personCount,
		"works_as": personCount, "works_at": personCount, "born_in": personCount,
		"has_skill": personCount, "located_in": 5, "friends": 930597,
	}
	for _, label := range []string{"name", "surname", "lives_in", "works_as", "works_at", "born_in", "has_skill", "located_in", "friends"} {
		got := countRows(client, base, edgePattern(label))
		ok := got == edgeExpected[label]
		if !ok {
			failed = true
		}
		fmt.Printf("  edges %-10s: %8d / %8d %s\n", label, got, edgeExpected[label], mark(ok))
		edges += got
	}

	if failed || nodes != expectedNodes || edges != expectedEdges {
		fatal("verify failed: total %d nodes / %d edges (expected %d / %d)", nodes, edges, expectedNodes, expectedEdges)
	}
	return nodes, edges
}

// --- main --------------------------------------------------------------------

func main() {
	baseURL := flag.String("base-url", "http://localhost:8080", "server address")
	wipe := flag.Bool("wipe", true, "delete existing nodes and edges before insert")
	chunkSize := flag.Int("chunk-size", 20000, "number of edges in one /mutate request")
	verifyFlag := flag.Bool("verify", true, "verify exact counts via /query after insert")
	flag.Parse()

	base := *baseURL
	client := &http.Client{Timeout: 10 * time.Minute}
	start := time.Now()
	fmt.Printf("→ target: %s (wipe=%v, chunk=%d, verify=%v)\n", base, *wipe, *chunkSize, *verifyFlag)

	// step 1: schema registration
	fmt.Println("→ registering labels (PUT /labels)")
	status, data, err := sendJSON(http.MethodPut, base+"/labels", map[string]any{
		"nodes": []map[string]any{
			{"name": "Person", "type": "string"},
			{"name": "Name", "type": "string"},
			{"name": "Surname", "type": "string"},
			{"name": "City", "type": "string"},
			{"name": "Job", "type": "string"},
			{"name": "Company", "type": "string"},
			{"name": "Skill", "type": "string"},
			{"name": "BirthYear", "type": "int"},
		},
		"edges": []string{"name", "surname", "friends", "lives_in", "works_as", "works_at", "located_in", "has_skill", "born_in"},
	})
	if err != nil {
		fatal("PUT /labels failed: %v", err)
	}
	if status < 200 || status > 299 {
		fatal("PUT /labels returned HTTP %d: %s", status, truncate(data, 500))
	}

	// step 2: delete existing data
	if *wipe {
		fmt.Println("→ deleting existing nodes (delete + detach) and attached edges")
		for _, lbl := range []string{"Person", "Name", "Surname", "City", "Job", "Company", "Skill", "BirthYear"} {
			var body deleteBody
			body.Type = "delete"
			body.Detach = true
			body.Targets = []string{"n"}
			body.Source.Type = "match"
			body.Source.Pattern = []map[string]any{{"type": "pattern", "nodes": []map[string]any{{"label": lbl, "bind": "n"}}}}
			res := putAndParse(client, base, "/mutate", body, fmt.Sprintf("wipe %s", lbl))
			fmt.Printf("  %s: deleted %d nodes and %d edges\n", lbl, res.NodesDeleted, res.EdgesDeleted)
		}
	} else {
		fmt.Println("→ wipe=false — keeping existing nodes")
	}

	// step 3: data generation
	fmt.Println("→ generating nodes and edges…")
	nodes := generateNodes()
	edges := generateEdges()
	if len(nodes) != expectedNodes {
		fatal("generator produced %d nodes (expected %d)", len(nodes), expectedNodes)
	}
	if len(edges) != expectedEdges {
		fatal("generator produced %d edges (expected %d)", len(edges), expectedEdges)
	}
	fmt.Printf("→ ready: %d nodes and %d edges\n", len(nodes), len(edges))

	// step 4: insert in chunks — chunk 0 carries all nodes + first edges
	var nodesCreated, edgesCreated int64
	chunk, off := 0, 0
	for {
		size := *chunkSize
		if off+size > len(edges) {
			size = len(edges) - off
		}
		var body insertBody
		body.Type = "insert"
		body.Pattern.Type = "pattern"
		if chunk == 0 {
			body.Pattern.Nodes = nodes
		}
		body.Pattern.Edges = edges[off : off+size]

		res := putAndParse(client, base, "/mutate", body, fmt.Sprintf("insert chunk %d", chunk))
		nodesCreated += res.NodesCreated
		edgesCreated += res.EdgesCreated
		fmt.Printf("  chunk %2d: %5d edges → nodes_created=%d edges_created=%d (total %d / %d)\n",
			chunk, size, res.NodesCreated, res.EdgesCreated, nodesCreated, edgesCreated)

		off += size
		chunk++
		if off >= len(edges) {
			break
		}
	}
	fmt.Println("✓ insert done")

	// step 5: check accumulated responses
	if *wipe && (nodesCreated != expectedNodes || edgesCreated != expectedEdges) {
		fatal("accumulated created: %d nodes / %d edges (expected %d / %d) — rerun with -wipe=true",
			nodesCreated, edgesCreated, expectedNodes, expectedEdges)
	}
	fmt.Printf("✓ accumulated from responses: nodes_created=%d, edges_created=%d (total %v)\n",
		nodesCreated, edgesCreated, time.Since(start).Round(time.Millisecond))

	// step 6: verify via /query
	if *verifyFlag {
		fmt.Println("→ verifying exact counts via /query…")
		n, e := verify(client, base)
		fmt.Printf("✓ DONE: %d nodes, %d edges (total %v)\n", n, e, time.Since(start).Round(time.Millisecond))
	} else {
		fmt.Printf("✓ DONE (without verify) (total %v)\n", time.Since(start).Round(time.Millisecond))
	}
}
