# Rule 03 — Schema first

- Use **only** the labels (nodes and edges) listed in `prompts/schema.md`.
  Do not invent labels, do not translate them, do not adapt them.
- Take the value of a constant node (`value`) exactly as written in the
  schema / in the examples (here they are strings — first and last names).
- Take edge direction from the schema. If the schema does not state a
  direction, query the edge in **both directions** (two edges in the pattern
  or `union` of two queries) and combine the results with `union` +
  `project` + `distinct`.
- If asked about something the schema does not cover (the label does not
  exist), generate an **empty match** (`{"type":"match","pattern":[]}`) —
  see `00-output.md`. Never invent a label ad-hoc.
- The rules are fully generic (no concrete labels). The example sections in
  the skills match the current data, but **the source of truth is always
  `schema.md`** — if they differ, `schema.md` wins.