package dto

import (
	"fmt"

	"github.com/relspeek-com/granitedb/query"
)

type Mapping struct {
	Pattern     Pattern `json:"pattern"`
	Expressions []Expr  `json:"expressions"`
}

type Query struct {
	Type string `json:"type"`

	// Match
	Parts []Pattern `json:"pattern,omitempty"`

	// Join, LeftJoin, AntiJoin, Union, Intersect, Diff
	Left  *Query `json:"left,omitempty"`
	Right *Query `json:"right,omitempty"`

	// Filter
	Input *Query `json:"input,omitempty"`
	Where *Expr  `json:"where,omitempty"`

	// Project
	Vars []string `json:"vars,omitempty"`

	// Rename
	Old string `json:"old,omitempty"`
	New string `json:"new,omitempty"`

	// Map
	Source  *Query   `json:"source,omitempty"`
	Mapping *Mapping `json:"mapping,omitempty"`
}

func (q Query) Create() (query.Query, error) {
	switch q.Type {
	case "match":
		parts := make([]query.PatternExpr, 0, len(q.Parts))
		for i, part := range q.Parts {
			p, err := part.Create()
			if err != nil {
				return nil, CErrAt(fmt.Sprintf(".pattern#%d", i), err)
			}

			parts = append(parts, p)
		}

		return query.MatchQuery{
			Pattern: query.Merge(parts...),
		}, nil

	case "join":
		left, right, err := q.createSides()
		if err != nil {
			return nil, err
		}

		return query.JoinQuery{Left: left, Right: right}, nil

	case "left_join":
		left, right, err := q.createSides()
		if err != nil {
			return nil, err
		}

		return query.LeftJoinQuery{Left: left, Right: right}, nil

	case "anti_join":
		left, right, err := q.createSides()
		if err != nil {
			return nil, err
		}

		return query.AntiJoinQuery{Left: left, Right: right}, nil

	case "union":
		left, right, err := q.createSides()
		if err != nil {
			return nil, err
		}

		return query.UnionQuery{Left: left, Right: right}, nil

	case "intersect":
		left, right, err := q.createSides()
		if err != nil {
			return nil, err
		}

		return query.IntersectQuery{Left: left, Right: right}, nil

	case "diff":
		left, right, err := q.createSides()
		if err != nil {
			return nil, err
		}

		return query.DiffQuery{Left: left, Right: right}, nil

	case "filter":
		input, err := q.createInput()
		if err != nil {
			return nil, err
		}

		if q.Where == nil {
			return nil, NewCreationError(".where", "missing where in filter query")
		}

		where, err := q.Where.Create()
		if err != nil {
			return nil, CErrAt(".where", err)
		}

		return query.FilterQuery{Input: input, Where: where}, nil

	case "project":
		vars := make([]query.Var, 0, len(q.Vars))
		for _, v := range q.Vars {
			vars = append(vars, query.Var(v))
		}

		input, err := q.createInput()
		if err != nil {
			return nil, err
		}

		return query.ProjectQuery{
			Input: input,
			Vars:  vars,
		}, nil

	case "rename":
		input, err := q.createInput()
		if err != nil {
			return nil, err
		}

		return query.RenameQuery{
			Input: input,
			Old:   query.Var(q.Old),
			New:   query.Var(q.New),
		}, nil

	case "distinct":
		input, err := q.createInput()
		if err != nil {
			return nil, err
		}

		return query.DistinctQuery{Input: input}, nil

	case "map":
		if q.Mapping == nil {
			return nil, NewCreationError(".mapping", "missing mapping in mapping query")
		}

		patternExpr, err := q.Mapping.Pattern.Create()
		if err != nil {
			return nil, CErrAt(".mapping.pattern", err)
		}

		pattern, ok := patternExpr.(query.Pattern)
		if !ok {
			return nil, NewCreationError(".mapping.pattern", "missing pattern in mapping query")
		}

		expressions := make([]query.Expr, 0, len(q.Mapping.Expressions))
		for i, v := range q.Mapping.Expressions {
			expr, err := v.Create()
			if err != nil {
				return nil, CErrAt(fmt.Sprintf(".mapping.expressions#%d", i), err)
			}

			expressions = append(expressions, expr)
		}

		if q.Source == nil {
			return nil, NewCreationError(".source", "source query is required")
		}

		source, err := q.Source.Create()
		if err != nil {
			return nil, CErrAt(".source", err)
		}

		return query.MapQuery{
			Source: source,
			Mapping: query.Mapping{
				Pattern:     pattern,
				Expressions: expressions,
			},
		}, nil

	case "":
		return nil, NewCreationError(".type", "missing expression type")
	}

	return nil, NewCreationError(".type", "unknown query type %q", q.Type)

}

func (q Query) createSides() (query.Query, query.Query, error) {
	if q.Left == nil {
		return nil, nil, NewCreationError(".left", "missing left query")
	}

	left, err := q.Left.Create()
	if err != nil {
		return nil, nil, CErrAt(".left", err)
	}

	if q.Right == nil {
		return nil, nil, NewCreationError(".right", "missing right query")
	}

	right, err := q.Right.Create()
	if err != nil {
		return nil, nil, CErrAt(".right", err)
	}

	return left, right, nil
}

func (q Query) createInput() (query.Query, error) {
	if q.Input == nil {
		return nil, NewCreationError(".input", "missing input query")
	}

	input, err := q.Input.Create()
	if err != nil {
		return nil, CErrAt(".input", err)
	}

	return input, nil
}
