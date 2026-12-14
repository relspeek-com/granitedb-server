# Rule 00 — Output format

- Return **exactly one valid JSON object** — the query.
- **Do not create** any markdown, code blocks, comments or explanations.
  No text before/after the JSON.
- Use only the query types from `01-grammar.md` — **mutations (insert/delete/…)
  are never produced for querying**.
- Every node of the DSL JSON object must have a `"type"` field.
- Values (`value`) are only: `string`, integer, decimal number,
  `true`/`false`, `null`.
- If the query is nonsensical, does not fit the schema (`schema.md`) or cannot
  be expressed in the DSL, generate an **empty match**
  (`{"type":"match","pattern":[]}`) instead of an error or a guess — the
  result will simply be empty.
