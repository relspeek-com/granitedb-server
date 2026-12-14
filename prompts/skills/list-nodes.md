# Skill: list-nodes — list all nodes of a given label

**When:** "list all people", "list of names", "what is in the DB at all".

## Vzor

```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [{"label": "<NODE_LABEL>", "bind": "n"}]}
 ]}
```

## Filled in for the current data (`schema.md`)

"list all people":
```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [{"label": "Person", "bind": "p"}]}
 ]}
```

"list all surnames":
```json
{"type": "match",
 "pattern": [
   {"type": "pattern",
    "nodes": [{"label": "Surname", "bind": "s"}]}
 ]}
```

## Notes

- The bind can be anything (here `p`/`s`), but keep it consistent within
  one query.
- The result rows contain the node value — see `schema.md` ("Sample
  value").
- To remove duplicate rows (rarely an issue for value-carrying labels),
  wrap in `distinct`.