# Schema — current database

> Generated **2026-11-12** from the running server:
> `GET /labels` + sample `POST /query` + `GET /query/{cursor}`.
> Sample values match `seed_big.go`.
> This is the **only place with concrete labels and values**.

## Nodes (labels)

| Label | Value type | Meaning | Sample values |
|---|---|---|---|
| `Person` | `string` | person; **value = unique ID**, not the name | "person-00001", "person-00002", "person-00010" |
| `Name` | `string` | first name (shared node) | "John", "Peter", "Charles" |
| `Surname` | `string` | surname (shared node) | "Smith", "Johnson", "Brown" |
| `City` | `string` | city of residence / company headquarters | "New York", "Los Angeles", "Chicago" |
| `Job` | `string` | occupation | "Teacher", "Programmer", "Doctor" |
| `Company` | `string` | employer | "School", "TechCorp", "Hospital" |
| `Skill` | `string` | skill (1 per person) | "Chess", "Guitar", "Cooking" |
| `BirthYear` | **`int`** | year of birth (1960–2005) | `1975`, `1990`, `2005` |

> **Important:** a person's first name and surname are **not** in the `Person`
> node value — that one carries only the unique ID (`person-00001`…). The
> name is always queried via the `name` → `Name` and `surname` → `Surname`
> edges.
> A query like "John Smith's friends" = find the `Person` with edges
> `name`→`John` **and** `surname`→`Smith`, then its `friends` edges.
> `BirthYear` is a **number** — in literals and in comparisons (`lt`/`gt`)
> write it without quotes: `{"type":"lit","value":1990}`.

## Edges (directed — `from` → `to`)

| Label | `from` → `to` | Meaning |
|---|---|---|
| `name` | `Person` → `Name` | person's first name |
| `surname` | `Person` → `Surname` | person's surname |
| `friends` | `Person` → `Person` | friendship; edges are stored **directed** — for "knows X", query both directions (see `skills/traverse-edges.md`) |
| `lives_in` | `Person` → `City` | city of residence |
| `works_as` | `Person` → `Job` | occupation |
| `works_at` | `Person` → `Company` | employer |
| `located_in` | `Company` → `City` | company headquarters (for multi-hop `Person → Company → City`) |
| `has_skill` | `Person` → `Skill` | skill (1 per person) |
| `born_in` | `Person` → `BirthYear` | year of birth |

## Sample data (real rows from the DB)

- Nodes:
  - `Person`: "person-00001", "person-00002", "person-00003", "person-00004", "person-00010"
  - `Name`: "John", "Peter" · `Surname`: "Smith", "Johnson"
  - `City`: "New York", "Los Angeles" · `Job`: "Teacher" · `Company`: "School", "TechCorp"
  - `Skill`: "Chess", "Guitar" · `BirthYear`: `1960`, `1975`, `1990`
- Edges (person John Smith = `person-00001`):
  - `person-00001 —name→ John`, `person-00001 —surname→ Smith`
  - `person-00001 —friends→ person-00002`, etc.
  - `person-00001 —lives_in→ New York`, `person-00001 —works_as→ Teacher`
  - `person-00001 —works_at→ School`, `School —located_in→ Los Angeles`
  - `person-00001 —has_skill→ Chess`, `person-00001 —born_in→ 1960`

## Regeneration (on data change)

```bash
# 1) labels
curl -s http://localhost:8080/labels

# 2) sample values for each node label — e.g. Person
R=$(curl -s -X POST http://localhost:8080/query \
  -H 'Content-Type: application/json' \
  -d '{"type":"match","pattern":[{"type":"pattern","nodes":[{"label":"Person","bind":"p"}]}]}')
CUR=$(echo "$R" | sed -n 's/.*"cursor" *: *"\([^"]*\)".*/\1/p')
curl -s "http://localhost:8080/query/$CUR?limit=5"
```

We collect:
- `NodeLabels` (name + type)
- `EdgeLabels` (name)
- 2–5 sample values for each label
- edge orientation (where `from` and where `to`)
