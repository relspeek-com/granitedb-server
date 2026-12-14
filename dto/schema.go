package dto

import (
	"fmt"

	"github.com/relspeek-com/granitedb/query"
)

type varDecl struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Label     string `json:"label,omitempty"`
	ValueType string `json:"type,omitempty"`
}

type Schema []varDecl

func SerializeSchema(s []query.VarDecl) (Schema, error) {
	vars := make(Schema, 0, len(s))
	for i, v := range s {
		var kind string
		switch v.Kind {
		case query.VarKindNode:
			kind = "node"
		case query.VarKindEdge:
			kind = "edge"
		case query.VarKindPath:
			kind = "path"
		default:
			return nil, NewSerializationError(fmt.Sprintf("#%d.kind", i), "unknown variable kind %d", v.Kind)
		}

		var valueType string
		if v.ValueTypeKnown {
			switch v.ValueType {
			case query.TypeString:
				valueType = "string"
			case query.TypeInt64:
				valueType = "int"
			case query.TypeFloat64:
				valueType = "float"
			case query.TypeBool:
				valueType = "bool"
			default:
				return nil, NewSerializationError(fmt.Sprintf("#%d.type", i), "unknown value type %d", v.ValueType)
			}
		}

		vars = append(vars, varDecl{
			Name:      string(v.Name),
			Kind:      kind,
			Label:     v.Label,
			ValueType: valueType,
		})
	}

	return vars, nil
}
