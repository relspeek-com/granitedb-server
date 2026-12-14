# Skill: project-distinct — shaping the result columns

**When:** "show only people", "show only surnames",
"remove duplicates", "rename a variable in the result".

## `project` — keep only the selected binds

```json
{"type": "project",
 "input": { /* any query */ },
 "vars": ["<bind1>", "<bind2>"]}
```

## `distinct` — remove duplicate rows

```json
{"type": "distinct",
 "input": { /* any query */ }}
```

## `rename` — rename a variable

```json
{"type": "rename",
 "input": { /* any query */ },
 "old": "<old_variable>",
 "new": "<new_variable>"}
```

## Filled in for the current data (`schema.md`)

"who is a friend of John Smith — show **only** the friends":
```json
{"type": "project",
 "input": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [
        {"label": "Person", "bind": "me"},
        {"label": "Person", "bind": "friend"}
      ],
      "edges": [
        {"from": {"label": "Person", "bind": "me"}, "label": "friends", "to": {"label": "Person", "bind": "friend"}},
        {"from": {"label": "Person", "bind": "me"}, "label": "name", "to": {"label": "Name", "value": "John"}},
        {"from": {"label": "Person", "bind": "me"}, "label": "surname", "to": {"label": "Surname", "value": "Smith"}}
      ]}
   ]},
 "vars": ["friend"]}
```

"unique surnames of all people":
```json
{"type": "distinct",
 "input": {
   "type": "project",
   "input": {
     "type": "match",
     "pattern": [
       {"type": "pattern",
        "nodes": [{"label": "Person", "bind": "p"}, {"label": "Surname", "bind": "s"}],
        "edges": [{"from": {"label": "Person", "bind": "p"}, "label": "surname", "to": {"label": "Surname", "bind": "s"}}]}
     ]},
   "vars": ["s"]}}
```

"people, but rename the bind `p` to `person`":
```json
{"type": "rename",
 "input": {
   "type": "match",
   "pattern": [
     {"type": "pattern", "nodes": [{"label": "Person", "bind": "p"}]}
   ]},
 "old": "p",
 "new": "person"}
```

## Errors and pitfalls

- `project.vars` must contain binds that `input` actually produces.
- `distinct` removes **whole rows** that are identical — if you want
  uniqueness on a single bind only, use `project` first, then `distinct`.
- `rename` must reference a bind that `input` produces.
- Chain: `project` → `distinct` → `rename` is a common and valid combination.