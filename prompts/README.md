# AI Prompts — natural language to GraniteDB query conversion

This directory contains **rules** (data-independent rules), **skills**
(parameterized query templates) and **schema.md** (description of the
current database). Together they form the system prompt for the AI that
generates a JSON query from a question.

## Structure

```
prompts/
  rules/
    00-output.md        # output format — clean JSON only
    01-grammar.md       # reference grammar of the DSL
    02-bindings.md      # semantics of binds, joins and expressions
    03-schema-first.md  # forbid guessing the schema
  skills/
    list-nodes.md       # list all nodes of a label
    filter-nodes.md     # nodes by value (constant or filter+eq)
    traverse-edges.md   # one-step neighborhood along edges
    paths.md            # paths (step / seq / alt / repeat)
    joins.md            # join / left_join / anti_join / union / intersect / diff
    project-distinct.md # project / rename / distinct
  schema.md             # CURRENT database (labels, types, samples)
```

## How to assemble the AI prompt

1. Add **all rules** (`rules/*.md` in order 00 → 03).
2. Add the selected **skills** according to the expected queries (or all of them).
3. Add **`schema.md`** at the end — the only place with concrete labels.

The rules and the template sections of the skills are deliberately generic
(placeholders `<NODE_LABEL>`, `<EDGE_LABEL>`, `<VALUE>`). Concrete data
belongs in `schema.md` — the "Filled in for the current data" sections in
the skills are illustrative only and hold only while they match `schema.md`.

## Extending

- **New database / different data:** rewrite `schema.md` (see "Regeneration" inside).
  Rules and skills remain unchanged.
- **New query template:** add a file to `skills/` with the same structure
  (When / Template / Filled in for the current data / Errors).
- **New rules:** add a file to `rules/` with a numeric prefix
  (e.g. `04-pagination.md`) — the ordering determines the position in the prompt.

## Supporting server endpoints

| Endpoint | Description |
|---|---|
| `GET /labels` | node labels (with value type) and edge labels in the database |
| `POST /query` | creates a relation → returns `cursor`, `pattern`, `schema` |
| `GET /query/{cursor}?limit=N` | page of results `{rows, end}` |
| `GET /openapi.yaml` | complete OpenAPI specification |
