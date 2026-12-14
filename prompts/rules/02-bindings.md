# Rule 02 — Bindings, joins and expressions

## Bindings (variables)

- A `bind` on a node/edge = a **variable name**.
- The same `bind` on two nodes in one pattern = the **same entity**
  (an edge joins two bindings).
- Variables that are not in any `project` are visible in `filter` and via
  `var` in expressions.
- Variables from a `match` can be used in `filter.where`, `project.vars`,
  `rename.old` and in expressions.
- `project` keeps only the listed variables — the rest disappear.

## Combining queries (join / left_join / anti_join / union / …)

- `join` / `left_join` / `anti_join` join `left` and `right` on the **same
  variables**: a row from the left and the right side is joined when it
  shares a variable value.
- `union`, `intersect`, `diff` combine **rows** (left side minus right side
  for `diff`).
- Both `left` and `right` are **complete queries** (they have their own
  `"type"`).

## Expressions (expr)

- `var` refers to a variable (binding).
- `field` picks a field of an entity: `value` (node value), `label`,
  `from`/`to` (edge endpoints).
- Comparisons `eq`/`neq`/`lt`/`lte`/`gt`/`gte` work on `left`/`right`.
- `and`/`or` combine two sub-expressions; `not` negates one expression
  (`inner`).
- `lit` is a constant value (string / number / boolean).

### ⚠️ Comparison with a constant

**Never** write `eq(var, lit)` directly — the server will reject it
(`cannot compare ValueType to string`). Always compare via `field.value`:

"node X with the same value as 'Jan'":
```json
{"type": "eq",
 "left": {"type": "field", "field": "value", "inner": {"type": "var", "name": "x"}},
 "right": {"type": "lit", "value": "Jan"}}
```

Or even better — a constant node directly in the pattern (see skill
`filter-nodes.md`); the optimizer turns it into a lookup by value.
