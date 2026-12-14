package dto

import (
	"math"

	"github.com/relspeek-com/granitedb/query"
)

func NewLiteral(value any) query.Value {
	switch v := value.(type) {
	case string:
		return query.Lit[string]{V: v}

	case float64:
		if v == math.Trunc(v) {
			return query.Lit[int64]{V: int64(v)}
		}

		return query.Lit[float64]{V: v}

	case bool:
		return query.Lit[bool]{V: v}
	}

	return nil
}

func SerializeValue(v query.Value) (any, error) {
	switch val := v.(type) {
	case query.Lit[string]:
		return val.V, nil

	case query.Lit[int64]:
		return val.V, nil

	case query.Lit[float64]:
		return val.V, nil

	case query.Lit[bool]:
		return val.V, nil
	}

	return nil, NewSerializationError(".type", "unsupported query value type %T", v)
}

type Expr struct {
	Type string `json:"type"`

	Var   string `json:"name,omitempty"`
	Lit   any    `json:"value,omitempty"`
	Field string `json:"field,omitempty"`

	Left  *Expr `json:"left,omitempty"`
	Right *Expr `json:"right,omitempty"`

	Inner *Expr `json:"inner,omitempty"`
}

func (e Expr) Create() (query.Expr, error) {
	switch e.Type {
	case "var":
		if e.Var == "" {
			return nil, NewCreationError(".name", "missing variable name")
		}

		return query.Var(e.Var), nil

	case "lit":
		value := NewLiteral(e.Lit)
		if value == nil {
			return nil, NewCreationError(".value", "unsupported literal type %T", e.Lit)
		}

		return value.(query.Expr), nil

	case "field":
		var field query.Access
		switch e.Field {
		case "value":
			field = query.AccessValue
		case "label":
			field = query.AccessLabel
		case "from":
			field = query.AccessFrom
		case "to":
			field = query.AccessTo
		case "":
			return nil, NewCreationError(".field", "missing field")
		default:
			return nil, NewCreationError(".field", "unknown field %q", e.Field)
		}

		if e.Inner == nil {
			return nil, NewCreationError(".inner", "missing inner expression in field expression")
		}

		inner, err := e.Inner.Create()
		if err != nil {
			return nil, CErrAt(".inner", err)
		}

		return query.FieldExpr{
			Inner: inner,
			Field: field,
		}, nil

	case "eq":
		left, right, err := e.createOperands()
		if err != nil {
			return nil, err
		}

		return query.Eq{Left: left, Right: right}, nil

	case "neq":
		left, right, err := e.createOperands()
		if err != nil {
			return nil, err
		}

		return query.Neq{Left: left, Right: right}, nil

	case "lt":
		left, right, err := e.createOperands()
		if err != nil {
			return nil, err
		}

		return query.Lt{Left: left, Right: right}, nil

	case "lte":
		left, right, err := e.createOperands()
		if err != nil {
			return nil, err
		}

		return query.Lte{Left: left, Right: right}, nil

	case "gt":
		left, right, err := e.createOperands()
		if err != nil {
			return nil, err
		}

		return query.Gt{Left: left, Right: right}, nil

	case "gte":
		left, right, err := e.createOperands()
		if err != nil {
			return nil, err
		}

		return query.Gte{Left: left, Right: right}, nil

	case "and":
		left, right, err := e.createOperands()
		if err != nil {
			return nil, err
		}

		return query.And{Left: left, Right: right}, nil

	case "or":
		left, right, err := e.createOperands()
		if err != nil {
			return nil, err
		}

		return query.Or{Left: left, Right: right}, nil

	case "not":
		if e.Inner == nil {
			return nil, NewCreationError(".inner", "missing inner expression in not expression")
		}

		inner, err := e.Inner.Create()
		if err != nil {
			return nil, CErrAt(".inner", err)
		}

		return query.Not{Inner: inner}, nil

	case "":
		return nil, NewCreationError(".type", "missing expression type")
	}

	return nil, NewCreationError(".type", "unknown expression type %q", e.Type)
}

func (e Expr) createOperands() (query.Expr, query.Expr, error) {
	if e.Left == nil {
		return nil, nil, NewCreationError(".left", "missing left expression")
	}

	left, err := e.Left.Create()
	if err != nil {
		return nil, nil, CErrAt(".left", err)
	}

	if e.Right == nil {
		return nil, nil, NewCreationError(".right", "missing right expression")
	}

	right, err := e.Right.Create()
	if err != nil {
		return nil, nil, CErrAt(".right", err)
	}

	return left, right, nil
}
