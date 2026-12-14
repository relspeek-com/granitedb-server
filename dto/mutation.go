package dto

import (
	"github.com/relspeek-com/granitedb"
	"github.com/relspeek-com/granitedb/query"
)

type Mutation struct {
	Type string `json:"type"`

	// Insert
	Pattern *Pattern `json:"pattern,omitempty"`

	// InsertFrom
	Source *Query `json:"source,omitempty"`

	// Delete
	Targets []string `json:"targets,omitempty"`
	Detach  bool     `json:"detach,omitempty"`

	// Rewrite
	LHS *Pattern `json:"lhs,omitempty"`
	RHS *Pattern `json:"rhs,omitempty"`

	// Contract
	Match *Pattern `json:"match,omitempty"`
	Into  *Node    `json:"into,omitempty"`
}

func (m Mutation) Create() (query.Mutation, error) {
	switch m.Type {
	case "insert":
		pattern, err := m.createPattern(".pattern", m.Pattern)
		if err != nil {
			return nil, err
		}

		return query.InsertMutation{
			Pattern: pattern,
		}, nil

	case "insert_from":
		source, err := m.createSource()
		if err != nil {
			return nil, err
		}

		var pattern query.Pattern
		if m.Pattern != nil {
			pattern, err = m.createPattern(".pattern", m.Pattern)
			if err != nil {
				return nil, err
			}
		}

		return query.InsertFromMutation{
			Source:     source,
			Pattern:    pattern,
			FromSource: m.Pattern == nil,
		}, nil

	case "delete":
		targets := make([]query.Var, 0, len(m.Targets))
		for _, target := range m.Targets {
			targets = append(targets, query.Var(target))
		}

		source, err := m.createSource()
		if err != nil {
			return nil, err
		}

		return query.DeleteMutation{
			Source:  source,
			Targets: targets,
			Detach:  m.Detach,
		}, nil

	case "rewrite":
		lhs, err := m.createPattern(".lhs", m.LHS)
		if err != nil {
			return nil, err
		}

		rhs, err := m.createPattern(".rhs", m.RHS)
		if err != nil {
			return nil, err
		}

		return query.RewriteMutation{
			LHS: lhs,
			RHS: query.Mapping{Pattern: rhs},
		}, nil
	}

	return nil, NewCreationError(".type", "unknown mutation type %q", m.Type)

}

func (m Mutation) createSource() (query.Query, error) {
	if m.Source == nil {
		return nil, NewCreationError(".source", "missing source query")
	}

	source, err := m.Source.Create()
	if err != nil {
		return nil, CErrAt(".source", err)
	}

	return source, nil
}

func (m Mutation) createPattern(path string, dtoPattern *Pattern) (query.Pattern, error) {
	if dtoPattern == nil {
		return query.Pattern{}, NewCreationError(path, "missing pattern")
	}

	patternDTO := *dtoPattern
	patternDTO.Type = "pattern"

	patternExpr, err := patternDTO.Create()
	if err != nil {
		return query.Pattern{}, CErrAt(path, err)
	}

	pattern, ok := patternExpr.(query.Pattern)
	if !ok {
		return query.Pattern{}, NewCreationError(path, "expected a pattern")
	}

	return pattern, nil
}

type MutationResult struct {
	NodesCreated int `json:"nodes_created,omitempty"`
	NodesDeleted int `json:"nodes_deleted,omitempty"`
	EdgesCreated int `json:"edges_created,omitempty"`
	EdgesDeleted int `json:"edges_deleted,omitempty"`
}

func SerializeMutationResult(mr granitedb.MutationResult) (MutationResult, error) {
	return MutationResult{
		NodesCreated: mr.NodesCreated,
		NodesDeleted: mr.NodesDeleted,
		EdgesCreated: mr.EdgesCreated,
		EdgesDeleted: mr.EdgesDeleted,
	}, nil
}
