# Skill: filter-nodes — nodes by value

**When:** "find the person John Smith", "all people with surname Smith",
"who is named Charles".

## Variant A — constant node in the pattern (best, preferred)

A constant is a node with `label` + `value` (no `bind`). The pattern then
also keeps the variable we are querying:

```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "<NODE_LABEL>", "bind": "<var>"},
      {"label": "<CONST_NODE_LABEL>", "value": "<VALUE>"}
    ],
    "edges": [
      {"from": {"label": "<NODE_LABEL>", "bind": "<var>"},
       "label": "<EDGE_LABEL>",
       "to":   {"label": "<CONST_NODE_LABEL>", "value": "<VALUE>"}}
    ]}
 ]}
```

> Include the constant **everywhere** it appears (in `nodes` as well as
> in the edges) — with the same `value`. A node in `nodes` without a
> `bind` is valid if an edge points to it (see the examples above).

## Variant B — `filter` + `eq` over `field.value`

Use when the condition cannot be expressed as a constant (or when you
want to combine multiple conditions via `and`/`or`):

```json
{"type": "filter",
 "input": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [{"label": "<NODE_LABEL>", "bind": "<var>"}]}
   ]},
 "where": {
   "type": "eq",
   "left": {"type": "field", "field": "value",
            "inner": {"type": "var", "name": "<var>"}},
   "right": {"type": "lit", "value": "<VALUE>"}
 }}
```

Combine multiple conditions via `and`/`or`; negation via `not` (`inner`).

## Filled in for the current data (`schema.md`)

"who is named John?" → find people whose `name` is `John`:
```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "Person", "bind": "p"},
      {"label": "Name", "value": "John"}
    ],
    "edges": [
      {"from": {"label": "Person", "bind": "p"},
       "label": "name",
       "to":   {"label": "Name", "value": "John"}}
    ]}
 ]}
```

"people with surname Smith":
```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [
      {"label": "Person", "bind": "p"},
      {"label": "Surname", "value": "Smith"}
    ],
    "edges": [
      {"from": {"label": "Person", "bind": "p"},
       "label": "surname",
       "to":   {"label": "Surname", "value": "Smith"}}
    ]}
 ]}
```

## Comparing int values (e.g. `BirthYear`)

`BirthYear` is an `int` — write literals and comparisons **without
quotes** (`lt`/`gt` work on numbers):

```json
{"type": "filter",
 "input": { ...query that binds the BirthYear node... },
 "where": {
    "type": "gt",
    "left": {"type": "field", "field": "value", "inner": {"type": "var", "name": "rok"}},
    "right": {"type": "lit", "value": 1990}}}
```

## Errors and pitfalls

- **Never** `eq(var, lit)` directly — see `rules/02-bindings.md`.
- A constant node must have the correct `label` (see `schema.md`).
- Edge direction per `schema.md` (here always `Person → Name/Surname`).