package dto

import (
	"fmt"

	"github.com/relspeek-com/granitedb/query"
)

type Node struct {
	Label string `json:"label"`
	Bind  string `json:"bind,omitempty"`
	Value any    `json:"value,omitempty"`
}

func SerializeNode(n query.NodeExpr) (Node, error) {
	switch node := n.(type) {
	case query.NodeVar:
		return Node{
			Label: node.Label,
			Bind:  string(node.Bind),
		}, nil

	case query.NodeConst:
		value, err := SerializeValue(node.Value)
		if err != nil {
			return Node{}, SErrAt(".value", err)
		}
		return Node{
			Label: node.Label,
			Value: value,
		}, nil

	case query.NodeBoundConst:
		value, err := SerializeValue(node.Value)
		if err != nil {
			return Node{}, SErrAt(".value", err)
		}
		return Node{
			Label: node.Label,
			Bind:  string(node.Bind),
			Value: value,
		}, nil

	case query.NodeAnon:
		return Node{}, nil
	}

	return Node{}, NewSerializationError(".type", "unsupported node expression type %T", n)
}

func (n Node) Create() (query.NodeExpr, error) {
	if n.Label == "" {
		if n.Bind != "" || n.Value != nil {
			return nil, NewCreationError(".label", "missing label in bound or valued node")
		}
		return query.NodeAnon{}, nil
	}

	value := NewLiteral(n.Value)
	if n.Value != nil && value == nil {
		return nil, NewCreationError(".value", "unsupported literal type %T", n.Value)
	}

	if n.Bind != "" && n.Value != nil {
		return query.NodeBoundConst{
			Label: n.Label,
			Bind:  query.Var(n.Bind),
			Value: value,
		}, nil
	}

	if n.Bind != "" {
		return query.NodeVar{
			Label: n.Label,
			Bind:  query.Var(n.Bind),
		}, nil
	}

	if n.Value != nil {
		return query.NodeConst{
			Label: n.Label,
			Value: value,
		}, nil
	}

	return nil, fmt.Errorf("invalid node")
}

type Edge struct {
	From  Node   `json:"from"`
	Label string `json:"label"`
	To    Node   `json:"to"`
	Bind  string `json:"bind,omitempty"`
}

func SerializeEdge(e query.EdgePattern) (Edge, error) {
	from, err := SerializeNode(e.From)
	if err != nil {
		return Edge{}, SErrAt(".from", err)
	}

	to, err := SerializeNode(e.To)
	if err != nil {
		return Edge{}, SErrAt(".to", err)
	}

	return Edge{
		From:  from,
		Label: e.Label,
		To:    to,
		Bind:  string(e.As),
	}, nil
}

func (e Edge) Create() (query.EdgePattern, error) {
	from, err := e.From.Create()
	if err != nil {
		return query.EdgePattern{}, CErrAt(".from", err)
	}

	to, err := e.To.Create()
	if err != nil {
		return query.EdgePattern{}, CErrAt(".to", err)
	}

	return query.EdgePattern{
		From:  from,
		Label: e.Label,
		To:    to,
		As:    query.Var(e.Bind),
	}, nil
}

type PathOptions struct {
	Traversal int `json:"traversal"`
}

type Path struct {
	Type string `json:"type"`

	// Step
	Label string `json:"label,omitempty"`

	// Through
	Edge string `json:"edge,omitempty"`
	Node string `json:"node,omitempty"`

	// Seq
	Steps []Path `json:"steps,omitempty"`

	// Alt
	Options []Path `json:"options,omitempty"`

	// Repeat
	Inner *Path `json:"inner,omitempty"`
	Min   int   `json:"min,omitempty"`
	Max   int   `json:"max,omitempty"`
}

func SerializePath(pe query.PathExpr) (Path, error) {
	switch path := pe.(type) {
	case query.EdgeStep:
		return Path{
			Type:  "step",
			Label: path.Label,
		}, nil

	case query.Through:
		return Path{
			Type: "through",
			Edge: path.EdgeLabel,
			Node: path.NodeLabel,
		}, nil

	case query.PathSeq:
		steps := make([]Path, 0, len(path.Steps))
		for i, step := range path.Steps {
			created, err := SerializePath(step)
			if err != nil {
				return Path{}, SErrAt(fmt.Sprintf(".steps#%d", i), err)
			}

			steps = append(steps, created)
		}

		return Path{
			Type:  "seq",
			Steps: steps,
		}, nil

	case query.PathAlt:
		options := make([]Path, 0, len(path.Options))
		for i, step := range path.Options {
			created, err := SerializePath(step)
			if err != nil {
				return Path{}, SErrAt(fmt.Sprintf(".options#%d", i), err)
			}

			options = append(options, created)
		}

		return Path{
			Type:    "alt",
			Options: options,
		}, nil

	case query.PathRepeat:
		inner, err := SerializePath(path.Inner)
		if err != nil {
			return Path{}, SErrAt(".inner", err)
		}

		return Path{
			Type:  "repeat",
			Inner: &inner,
			Min:   path.Min,
			Max:   path.Max,
		}, nil
	}

	return Path{}, NewSerializationError(".type", "unsupported path expression type %T", pe)
}

func (p Path) Create() (query.PathExpr, error) {
	switch p.Type {
	case "step":
		return query.EdgeStep{
			Label: p.Label,
		}, nil

	case "through":
		return query.Through{
			EdgeLabel: p.Edge,
			NodeLabel: p.Node,
		}, nil

	case "seq":
		steps := make([]query.PathExpr, 0, len(p.Steps))
		for i, step := range p.Steps {
			created, err := step.Create()
			if err != nil {
				return nil, CErrAt(fmt.Sprintf(".steps#%d", i), err)
			}

			steps = append(steps, created)
		}

		return query.PathSeq{
			Steps: steps,
		}, nil

	case "alt":
		options := make([]query.PathExpr, 0, len(p.Options))
		for i, step := range p.Options {
			created, err := step.Create()
			if err != nil {
				return nil, CErrAt(fmt.Sprintf(".options#%d", i), err)
			}

			options = append(options, created)
		}

		return query.PathAlt{
			Options: options,
		}, nil

	case "repeat":
		if p.Inner == nil {
			return nil, NewCreationError(".inner", "repeat path requires an inner path")
		}

		inner, err := p.Inner.Create()
		if err != nil {
			return nil, CErrAt(".inner", err)
		}

		return query.PathRepeat{
			Inner: inner,
			Min:   p.Min,
			Max:   p.Max,
		}, nil

	case "":
		return nil, NewCreationError(".type", "missing path type")
	}

	return nil, NewCreationError(".type", "unknown path type %q", p.Type)
}

type PathEdge struct {
	From    Node        `json:"from"`
	To      Node        `json:"to"`
	Path    Path        `json:"path"`
	Bind    string      `json:"bind"`
	Options PathOptions `json:"options"`
}

func SerializePathEdge(e query.PathEdge) (PathEdge, error) {
	from, err := SerializeNode(e.From)
	if err != nil {
		return PathEdge{}, SErrAt(".from", err)
	}

	to, err := SerializeNode(e.To)
	if err != nil {
		return PathEdge{}, SErrAt(".to", err)
	}

	path, err := SerializePath(e.Path)
	if err != nil {
		return PathEdge{}, SErrAt(".path", err)
	}

	return PathEdge{
		From: from,
		To:   to,
		Path: path,
		Bind: string(e.As),
		Options: PathOptions{
			Traversal: int(e.Options.Traversal),
		},
	}, nil
}

func (p PathEdge) Create() (query.PathEdge, error) {
	from, err := p.From.Create()
	if err != nil {
		return query.PathEdge{}, CErrAt(".from", err)
	}

	to, err := p.To.Create()
	if err != nil {
		return query.PathEdge{}, CErrAt(".to", err)
	}

	path, err := p.Path.Create()
	if err != nil {
		return query.PathEdge{}, CErrAt(".path", err)
	}

	return query.PathEdge{
		From: from,
		To:   to,
		Path: path,
		As:   query.Var(p.Bind),
		Options: query.PathOptions{
			Traversal: query.PathTraversalType(p.Options.Traversal),
		},
	}, nil
}

type Pattern struct {
	Type string `json:"type"`

	// Pattern
	Nodes     []Node     `json:"nodes,omitempty"`
	Edges     []Edge     `json:"edges,omitempty"`
	PathEdges []PathEdge `json:"path_edges,omitempty"`

	// Node
	Label string `json:"label,omitempty"`
	Bind  string `json:"bind,omitempty"`
	Value any    `json:"value,omitempty"`

	// Edge
	From *Node `json:"from,omitempty"`
	To   *Node `json:"to,omitempty"`

	// PathEdge
	Path    *Path        `json:"path,omitempty"`
	Options *PathOptions `json:"options,omitempty"`
}

func SerializePattern(p query.Pattern) (Pattern, error) {
	nodes := make([]Node, 0, len(p.Nodes))
	for i, node := range p.Nodes {
		created, err := SerializeNode(node)
		if err != nil {
			return Pattern{}, SErrAt(fmt.Sprintf(".nodes#%d", i), err)
		}

		nodes = append(nodes, created)
	}

	edges := make([]Edge, 0, len(p.Edges))
	for i, edge := range p.Edges {
		created, err := SerializeEdge(edge)
		if err != nil {
			return Pattern{}, SErrAt(fmt.Sprintf(".edges#%d", i), err)
		}

		edges = append(edges, created)
	}

	pathEdges := make([]PathEdge, 0, len(p.PathEdges))
	for i, pathEdge := range p.PathEdges {
		created, err := SerializePathEdge(pathEdge)
		if err != nil {
			return Pattern{}, SErrAt(fmt.Sprintf(".path_edges#%d", i), err)
		}

		pathEdges = append(pathEdges, created)
	}

	return Pattern{
		Type:      "pattern",
		Nodes:     nodes,
		Edges:     edges,
		PathEdges: pathEdges,
	}, nil
}

func (p Pattern) Create() (query.PatternExpr, error) {
	switch p.Type {
	case "pattern":
		nodes := make([]query.NodeExpr, 0, len(p.Nodes))
		edges := make([]query.EdgePattern, 0, len(p.Edges))
		pathEdges := make([]query.PathEdge, 0, len(p.PathEdges))

		for i, node := range p.Nodes {
			created, err := node.Create()
			if err != nil {
				return nil, CErrAt(fmt.Sprintf(".nodes#%d", i), err)
			}

			nodes = append(nodes, created)
		}

		for i, edge := range p.Edges {
			created, err := edge.Create()
			if err != nil {
				return nil, CErrAt(fmt.Sprintf(".edges#%d", i), err)
			}

			edges = append(edges, created)
		}

		for i, pathEdge := range p.PathEdges {
			created, err := pathEdge.Create()
			if err != nil {
				return nil, CErrAt(fmt.Sprintf(".path_edges#%d", i), err)
			}

			pathEdges = append(pathEdges, created)
		}

		return query.Pattern{
			Nodes:     nodes,
			Edges:     edges,
			PathEdges: pathEdges,
		}, nil

	case "node":
		return Node{
			Label: p.Label,
			Bind:  p.Bind,
			Value: p.Value,
		}.Create()

	case "edge":
		e := Edge{
			Label: p.Label,
			Bind:  p.Bind,
		}

		if p.From != nil {
			e.From = *p.From
		}

		if p.To != nil {
			e.To = *p.To
		}

		return e.Create()

	case "path_edge":
		pe := PathEdge{
			Bind: p.Bind,
		}

		if p.From != nil {
			pe.From = *p.From
		}

		if p.To != nil {
			pe.To = *p.To
		}

		if p.Path != nil {
			pe.Path = *p.Path
		}

		if p.Options != nil {
			pe.Options = *p.Options
		}

		return pe.Create()

	case "":
		return nil, NewCreationError(".type", "missing pattern type")

	}

	return nil, NewCreationError(".type", "unknown pattern type %q", p.Type)
}
