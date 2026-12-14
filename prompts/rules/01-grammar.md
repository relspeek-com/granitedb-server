# Rule 01 — DSL grammar

A query is a recursive JSON object. Every object **must** have a `"type"`.

## Query types and required fields

| `type` | Required fields | Description |
|---|---|---|
| `match` | `pattern` (array of Pattern) | finds patterns in the graph |
| `join` | `left`, `right` (Query) | inner join on the same bindings |
| `left_join` | `left`, `right` (Query) | keeps left rows without a match too |
| `anti_join` | `left`, `right` (Query) | left rows that do not join |
| `union` | `left`, `right` (Query) | union (no duplicates) |
| `intersect` | `left`, `right` (Query) | intersection (no duplicates) |
| `diff` | `left`, `right` (Query) | `left \ right` (no duplicates) |
| `filter` | `input` (Query), `where` (Expr) | filters rows by an expression |
| `project` | `input` (Query), `vars` (array of string) | keeps only the listed bindings |
| `rename` | `input` (Query), `old`, `new` (string) | renames a variable |
| `distinct` | `input` (Query) | removes duplicate rows |
| `map` | `source` (Query), `mapping` | recursive sub-query per row |

`mapping` = `{"pattern": Pattern, "expressions": [Expr]}`.

## Pattern

| `type` | Required fields |
|---|---|
| `pattern` | — (optionally `nodes[]`, `edges[]`, `path_edges[]`) |
| `node` | `label` (+ optionally `bind`, `value`) |
| `edge` | `from`, `to`, `label` (+ optionally `bind`) |
| `path_edge` | `from`, `to`, `path`, `bind` |

### Node

```json
{"label": "<NODE_LABEL>", "bind": "<var>", "value": "<VALUE|number|bool|null>"}
```

- `label` + `bind` → variable (the node is looked up)
- `label` + `value` → constant (the node with this value)
- `label` + `bind` + `value` → variable constrained to the value
- `label` is **required** — a node without a label is rejected by the
  server ("missing label in bound or valued node")

### Edge

```json
{"from": <Node>, "label": "<EDGE_LABEL>", "to": <Node>, "bind": "<var>"}
```

Direction is **oriented**: `from` → `to`. For edges whose direction is
not clear, query in both directions (two edges or `union`).

## Path (pro `path_edge`)

| `type` | Required fields | Description |
|---|---|---|
| `step` | `label` | exactly one edge of `label` |
| `through` | `edge`, `node` | through edge `edge` at node `node` |
| `seq` | `steps[]` (Path) | in sequence |
| `alt` | `options[]` (Path) | any of the options |
| `repeat` | `inner` (Path), `min`, `max` | repetition, `min`/`max` = number of repetitions |

```json
{"from": <Node>, "to": <Node>,
 "path": {"type": "repeat", "inner": {"type": "step", "label": "<EDGE_LABEL>"}, "min": 1, "max": 3},
 "bind": "<var>"}
```

## Expr (expressions for `filter.where` and `mapping.expressions`)

| `type` | Required fields |
|---|---|
| `var` | `name` (bind) |
| `lit` | `value` |
| `field` | `field` (`value`|`label`|`from`|`to`), `inner` (Expr) |
| `eq`, `neq` | `left`, `right` (Expr) |
| `lt`, `lte`, `gt`, `gte` | `left`, `right` (Expr) |
| `and`, `or` | `left`, `right` (Expr) |
| `not` | `inner` (Expr) |

`field` access to an entity: `value` = node value, `label` = node label,
`from`/`to` = edge endpoints.
