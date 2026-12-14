# Skill: paths — paths over multiple edges

**When:** "a friend of a friend", "path A → B via C",
"everything 2–3 hops from X", "where the path goes through node P".

## Building blocks of `path`

| `type` | Fields | Means |
|---|---|---|
| `step` | `label` | exactly one edge `label` |
| `through` | `edge`, `node` | via the edge `edge` connected to node `node` |
| `seq` | `steps[]` | in sequence (A → B → C) |
| `alt` | `options[]` | any of the options |
| `repeat` | `inner`, `min`, `max` | `inner` repeated `min`–`max` times |

## Template — `path_edge` inside the pattern

```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "<FROM_LABEL>", "bind": "a"},
      {"label": "<TO_LABEL>", "bind": "b"}
    ],
    "path_edges": [
      {"from": {"label": "<FROM_LABEL>", "bind": "a"},
       "to":   {"label": "<TO_LABEL>", "bind": "b"},
       "path": { "type": "<step|seq|alt|repeat|through>", ... },
       "bind": "e"}
    ]}
 ]}
```

## Filled in for the current data (`schema.md`)

### "a friend of a friend" (exactly 2 hops)

```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "Person", "bind": "me"},
      {"label": "Person", "bind": "ff"}
    ],
    "path_edges": [
      {"from": {"label": "Person", "bind": "me"},
       "to":   {"label": "Person", "bind": "ff"},
       "path": {
         "type": "repeat",
         "inner": {"type": "step", "label": "friends"},
         "min": 2,
         "max": 2
       },
       "bind": "e"}
    ]}
 ]}
```

### "2 to 3 hops"

Same, just with `"min": 2, "max": 3`.

### "via a specific person" (`seq` with `step` + filtered node)

If the path must go through a specific person, use `seq` and
add the constant as the intermediate node, or use `through`:

```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "Person", "bind": "a"},
      {"label": "Person", "bind": "via"},
      {"label": "Person", "bind": "b"}
    ],
    "edges": [
      {"from": {"label": "Person", "bind": "a"}, "label": "friends", "to": {"label": "Person", "bind": "via"}},
      {"from": {"label": "Person", "bind": "via"}, "label": "friends", "to": {"label": "Person", "bind": "b"}}
    ]}
 ]}
```

### "who is within 3 hops of John in the friend network?" (`repeat` 1–3)

```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "Person", "bind": "jan"},
      {"label": "Person", "bind": "x"}
    ],
    "path_edges": [
      {"from": {"label": "Person", "bind": "jan"},
       "to":   {"label": "Person", "bind": "x"},
       "path": {
         "type": "repeat",
         "inner": {"type": "step", "label": "friends"},
         "min": 1,
         "max": 3
       },
       "bind": "e"},
      {"from": {"label": "Person", "bind": "jan"},
       "label": "name",
       "to":   {"label": "Name", "value": "John"}}
    ]}
 ]}
```

## Errors and pitfalls

- `repeat` requires `inner`, `min`, `max` (min ≤ max).
- `path_edge` **must** have a `bind` (even if you do not need it).
- `path` goes in `path_edges[]`, not in `edges[]`.
- After `repeat`/`alt` you will often get duplicate rows — wrap in `distinct`.