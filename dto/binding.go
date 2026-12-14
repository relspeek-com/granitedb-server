package dto

import (
	"fmt"

	"github.com/relspeek-com/granitedb/graph"
	"github.com/relspeek-com/granitedb/query"
)

type BindingValue struct {
	Type string `json:"type"`

	// Node
	Label string `json:"label,omitempty"`
	Value any    `json:"value,omitempty"`

	// Edge
	From *Node `json:"from,omitempty"`
	To   *Node `json:"to,omitempty"`

	// Path
	Edges []Edge `json:"edges,omitempty"`
}

func SerializeBindingValue(bv any) (BindingValue, error) {
	switch val := bv.(type) {
	case graph.Node:
		value, err := SerializeValue(val.Value)
		if err != nil {
			return BindingValue{}, SErrAt(".value", err)
		}

		return BindingValue{
			Type:  "node",
			Label: val.Label,
			Value: value,
		}, nil

	case graph.Edge:
		fromValue, err := SerializeValue(val.From.Value)
		if err != nil {
			return BindingValue{}, SErrAt(".from.value", err)
		}

		toValue, err := SerializeValue(val.To.Value)
		if err != nil {
			return BindingValue{}, SErrAt(".to.value", err)
		}

		return BindingValue{
			Type: "edge",
			From: &Node{
				Label: val.From.Label,
				Value: fromValue,
			},
			Label: val.Label,
			To: &Node{
				Label: val.To.Label,
				Value: toValue,
			},
		}, nil

	case graph.Path:
		edges := make([]Edge, 0, len(val))
		for i, edge := range val {
			fromValue, err := SerializeValue(edge.From.Value)
			if err != nil {
				return BindingValue{}, SErrAt(fmt.Sprintf(".edges#%d.from.value", i), err)
			}

			toValue, err := SerializeValue(edge.To.Value)
			if err != nil {
				return BindingValue{}, SErrAt(fmt.Sprintf(".edges#%d.to.value", i), err)
			}

			edges = append(edges, Edge{
				From: Node{
					Label: edge.From.Label,
					Value: fromValue,
				},
				Label: edge.Label,
				To: Node{
					Label: edge.To.Label,
					Value: toValue,
				},
			})
		}

		return BindingValue{
			Type:  "path",
			Edges: edges,
		}, nil

	case query.Value:
		value, err := SerializeValue(val)
		if err != nil {
			return BindingValue{}, SErrAt(".value", err)
		}

		return BindingValue{
			Type:  "lit",
			Value: value,
		}, nil

	}

	return BindingValue{}, NewSerializationError(".type", "unsupported binding value type %T", bv)
}

type Binding map[string]BindingValue

func SerializeBinding(b graph.Binding) (Binding, error) {
	binding := make(Binding, len(b))

	for k, bv := range b {
		value, err := SerializeBindingValue(bv)
		if err != nil {
			return nil, SErrAt(fmt.Sprintf(".%s", k), err)
		}
		binding[string(k)] = value
	}

	return binding, nil
}
