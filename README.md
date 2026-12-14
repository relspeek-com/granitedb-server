# GraniteDB Server

Run [GraniteDB](https://github.com/relspeek-com/granitedb) as an HTTP service.
Clients send JSON to register labels, write graph data and read query results
in batches. The embedded browser UI lets you explore the graph without writing
a Go client.

## Run locally

Use Go 1.25.0 or later. If the GraniteDB repositories are private, configure
Git with read access to `relspeek-com/granitedb` and `relspeek-com/granitedb-indexes`
and include `github.com/relspeek-com` in `GOPRIVATE`.

```sh
git clone https://github.com/relspeek-com/granitedb-server.git
cd granitedb-server
go run .
```

Open [the browser UI](http://localhost:8080/ui/) or
[Swagger UI](http://localhost:8080/swagger/). Data lives in `storage/` under
the working directory and persists across restarts.

**Use a trusted development environment.** The server listens on all interfaces
on port 8080 and accepts writes without authentication. Keep it off public networks.

## Write and read one node

In a second terminal, start with an empty development store. Register a string
label and insert a single person.

```sh
base=http://localhost:8080
curl -fsS -X PUT "$base/labels" -H 'Content-Type: application/json' \
  -d '{"nodes":[{"name":"Person","type":"string"}]}'

curl -fsS -X PUT "$base/mutate" -H 'Content-Type: application/json' \
  -d '{"type":"insert","pattern":{"type":"pattern","nodes":[{"label":"Person","value":"Alice"}]}}'
```

Match every person and bind each node to `person`. The response contains a
cursor, the matched pattern and the result schema.

```sh
curl -fsS "$base/query" -H 'Content-Type: application/json' \
  -d '{"type":"match","pattern":[{"type":"pattern","nodes":[{"label":"Person","bind":"person"}]}]}'
```

Copy the returned `cursor` value into the next command within 30 seconds.

```sh
curl -fsS "$base/query/REPLACE_WITH_CURSOR?limit=100"
```

```json
{"rows":[{"person":{"type":"node","label":"Person","value":"Alice"}}],"end":true}
```

For larger results, repeat the GET request until `end` is true. The default
batch size is 100 rows and the maximum is 1,000. An idle cursor expires after
30 seconds. Start a new query if the server returns 404 for an expired cursor.

## Documentation

- [OpenAPI specification](openapi.yaml) describes the requests and responses.
- [JSON query grammar](prompts/rules/01-grammar.md) and [binding rules](prompts/rules/02-bindings.md) cover patterns, joins and expressions.
- [Prompt files](prompts/README.md) describe optional natural-language queries.
  Configure `AI_BASE_URL`, `AI_MODEL` and `AI_API_KEY` in the
  environment or a local `.env` file. The AI endpoints send the question and
  assembled prompt to Open WebUI. The example above requires no AI service.

Run `go test ./...` to check the server. The optional [dataset script](seed_people.sh)
deletes existing data by default. Use it only with a disposable store.

## Related projects

- [GraniteDB](https://github.com/relspeek-com/granitedb) provides the Go graph engine and query algebra.
- [GraniteDB Indexes](https://github.com/relspeek-com/granitedb-indexes) provides indexed collections and persistence.


## License

GraniteDB is dual-licensed:

- **Open source:** [GNU Affero General Public License v3.0 only](LICENSING.md) (AGPL-3.0-only) – free to use, modify and share, including commercially, as long as you comply with the AGPL.
- **Commercial:** for proprietary applications, embedding, white-label use or managed services without the AGPL obligations, a commercial license is available from Relspeek – see [COMMERCIAL-LICENSE.md](COMMERCIAL-LICENSE.md).

Official paid support and SLA are provided by Relspeek: **support@relspeek.eu**.

Details and FAQ: [LICENSING.md](LICENSING.md) · Contributing (CLA required): [CONTRIBUTING.md](CONTRIBUTING.md) · Trademarks: [TRADEMARKS.md](TRADEMARKS.md)

Copyright © 2024-2026 Relspeek and GraniteDB contributors.
