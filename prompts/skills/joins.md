# Skill: joins — join, union, intersection, difference

**When:** "who has friends and also surname Smith",
"people who know both Jane and Peter",
"who does not know Jane", "people named A or B".

## `join` — intersection of rows on the same variable

Joined on the bind that appears on **both** sides and carries the same
entity:

```json
{"type": "join",
 "left": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [
        {"label": "<L_LABEL>", "bind": "x"},
        {"label": "<CONST_L>", "value": "<VALUE>"}
      ],
      "edges": [
        {"from": {"label": "<L_LABEL>", "bind": "x"},
         "label": "<L_EDGE>",
         "to":   {"label": "<CONST_L>", "value": "<VALUE>"}}
      ]}
   ]},
 "right": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [
        {"label": "<R_LABEL>", "bind": "x"},
        {"label": "<R_OTHER>", "bind": "y"}
      ],
      "edges": [
        {"from": {"label": "<R_LABEL>", "bind": "x"},
         "label": "<R_EDGE>",
         "to":   {"label": "<R_OTHER>", "bind": "y"}}
      ]}
   ]}}
```

**Filled in:** "who is a friend and has surname Smith":
```json
{"type": "join",
 "left": {
   "type": "match",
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
   ]},
 "right": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [{"label": "Person", "bind": "p"}, {"label": "Person", "bind": "f"}],
      "edges": [{"from": {"label": "Person", "bind": "p"},
                 "label": "friends",
                 "to":   {"label": "Person", "bind": "f"}}]}
   ]}}
```
Note: on the left side `p` is restricted to people with surname Smith; on
the right side `p` is any person with a friend. Joining on `p` returns
people who have friends **and** have surname Smith.

## `left_join` — keep the left, fill in the right

Same as `join`, but left rows without a match are kept (empty `f`):

```json
{"type": "left_join",
 "left": {
   "type": "match",
   "pattern": [
     {"type": "pattern", "nodes": [{"label": "Person", "bind": "p"}]}
   ]},
 "right": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [{"label": "Person", "bind": "p"}, {"label": "Person", "bind": "f"}],
      "edges": [{"from": {"label": "Person", "bind": "p"},
                 "label": "friends",
                 "to":   {"label": "Person", "bind": "f"}}]}
   ]}}
```
→ all people (`p`); those who have a friend also get `f`.

## `anti_join` — "who does **not know** X"

```json
{"type": "anti_join",
 "left": {
   "type": "match",
   "pattern": [
     {"type": "pattern", "nodes": [{"label": "Person", "bind": "p"}]}
   ]},
 "right": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [
        {"label": "Person", "bind": "p"},
        {"label": "Person", "bind": "x"},
        {"label": "Name", "value": "Jane"}
      ],
      "edges": [
        {"from": {"label": "Person", "bind": "p"}, "label": "friends", "to": {"label": "Person", "bind": "x"}},
        {"from": {"label": "Person", "bind": "x"}, "label": "name", "to": {"label": "Name", "value": "Jane"}}
      ]}
   ]}}
```
→ all people who do **not** have a friend named Jane.

## `union` / `intersect` / `diff` — set operations

- `union` — union (without duplicates)
- `intersect` — intersection
- `diff` — `left \ right`

**Filled in:** "people with surname Smith or Johnson":
```json
{"type": "union",
 "left": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [{"label": "Person", "bind": "p"}, {"label": "Surname", "value": "Smith"}],
      "edges": [{"from": {"label": "Person", "bind": "p"},
                 "label": "surname",
                 "to":   {"label": "Surname", "value": "Smith"}}]}
   ]},
 "right": {
   "type": "match",
   "pattern": [
     {"type": "pattern",
      "nodes": [{"label": "Person", "bind": "p"}, {"label": "Surname", "value": "Johnson"}],
      "edges": [{"from": {"label": "Person", "bind": "p"},
                 "label": "surname",
                 "to":   {"label": "Surname", "value": "Johnson"}}]}
   ]}}
```

## Errors and pitfalls

- `join`/`left_join`/`anti_join` **require** both sides (`left`, `right`).
- The join bind must be **the same** on both sides.
- `union`/`intersect`/`diff` operate on **whole rows** — make sure both
  sides have comparable binds (ideally the same one).
- After `left_join`, `f` (the right bind) may be missing — do not use
  it in further conditions unless you guard against it.