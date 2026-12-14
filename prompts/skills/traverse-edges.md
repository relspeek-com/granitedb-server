# Skill: traverse-edges — one-step neighborhood along an edge

**When:** "who are John's friends", "people who know X",
"the connection between A and B", "who is friends with Y".

## Template — default direction `from → to`

```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "<FROM_LABEL>", "bind": "a"},
      {"label": "<TO_LABEL>", "bind": "b"}
    ],
    "edges": [
      {"from": {"label": "<FROM_LABEL>", "bind": "a"},
       "label": "<EDGE_LABEL>",
       "to":   {"label": "<TO_LABEL>", "bind": "b"}}
    ]}
 ]}
```

## Restricting the source node to a specific value

Add a constant, or use variant A from `filter-nodes.md`:

```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "<FROM_LABEL>", "bind": "a"},
      {"label": "<TO_LABEL>", "bind": "b"},
      {"label": "<CONST_LABEL>", "value": "<VALUE>"}
    ],
    "edges": [
      {"from": {"label": "<FROM_LABEL>", "bind": "a"},
       "label": "<EDGE_LABEL>",
       "to":   {"label": "<TO_LABEL>", "bind": "b"}},
      {"from": {"label": "<CONST_LABEL>", "value": "<VALUE>"},
       "label": "<CONST_EDGE>",
       "to":   {"label": "<FROM_LABEL>", "bind": "a"}}
    ]}
 ]}
```

## Undirected neighbor (both directions)

The default `edge` is directed. If you want "who is a friend" and
friendship is bidirectional, unify both directions via `union`:

```json
{"type": "union",
 "left": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [{"label": "Person", "bind": "a"}, {"label": "Person", "bind": "b"}],
      "edges": [{"from": {"label": "Person", "bind": "a"},
                 "label": "friends",
                 "to":   {"label": "Person", "bind": "b"}}]}
   ]},
 "right": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [{"label": "Person", "bind": "b"}, {"label": "Person", "bind": "a"}],
      "edges": [{"from": {"label": "Person", "bind": "b"},
                 "label": "friends",
                 "to":   {"label": "Person", "bind": "a"}}]}
   ]}}
```

## Filled in for the current data (`schema.md`)

"who are John Smith's friends?":
```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "Person", "bind": "me"},
      {"label": "Person", "bind": "friend"}
    ],
    "edges": [
      {"from": {"label": "Person", "bind": "me"},
       "label": "friends",
       "to":   {"label": "Person", "bind": "friend"}},
      {"from": {"label": "Person", "bind": "me"},
       "label": "name",
       "to":   {"label": "Name", "value": "John"}},
      {"from": {"label": "Person", "bind": "me"},
       "label": "surname",
       "to":   {"label": "Surname", "value": "Smith"}}
    ]}
 ]}
```

## Multi-hop (chain of edges through intermediates)

For "who works at a company in Los Angeles?", chain the edges in a single
pattern — the intermediate (`Company`) stays as a bind:

```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "Person", "bind": "p"},
      {"label": "Company", "bind": "c"},
      {"label": "City", "value": "Los Angeles"}
    ],
    "edges": [
      {"from": {"label": "Person", "bind": "p"},
       "label": "works_at",
       "to":   {"label": "Company", "bind": "c"}},
      {"from": {"label": "Company", "bind": "c"},
       "label": "located_in",
       "to":   {"label": "City", "value": "Los Angeles"}}
    ]}}
 ]}
```

The length of the chain is not limited — as long as every edge connects two
nodes (binds or constants) from the same pattern.

## Errors and pitfalls

- Always provide `from`, `label`, `to` — if any is missing, the query is
  rejected.
- Edge direction per `schema.md`; if the direction is unclear, use `union`
  of both directions.
- After `union` you may get duplicate rows — wrap in `distinct`.