# mealie-cli

A command line client for the [Mealie](https://mealie.io) recipe manager REST API. The binary is `mealie`.

It targets Mealie v3.33.0 and is built for scripts and AI agents first: results are JSON on stdout, errors are one
JSON object on stderr, exit codes are stable, and nothing prompts unless stdin is a terminal and a value is missing.

## Install

Requires Go 1.25.

```sh
go install github.com/damione1/mealie-cli/cmd/mealie@latest
```

Or from a clone:

```sh
make build   # produces ./mealie
```

## Setup

Create an API token in Mealie (profile, API tokens), then store it with the server URL:

```sh
mealie setup
```

Interactive setup asks for the URL and the token (hidden input). Non-interactive, for scripts and agents:

```sh
printf '%s' "$MEALIE_TOKEN" | mealie setup --url https://mealie.example.com --api-key-stdin
```

`setup` checks the server (`/api/app/about`) and the token (`/api/users/self`) before writing anything; skip that
with `--no-verify`. The config file is `~/.config/mealie-cli/config.yaml` (or `$XDG_CONFIG_HOME/mealie-cli/config.yaml`),
written with mode 0600.

```sh
mealie config show   # effective URL and masked key, with the source of each
mealie config path   # config file location
```

### Configuration sources

Highest precedence first:

1. Flags `--url`, `--api-key`
2. Environment `MEALIE_URL`, `MEALIE_API_KEY`
3. A `.env` file: `./.env`, or the file given by `--env-file` / `MEALIE_ENV_FILE` (only `MEALIE_*` keys are read)
4. The config file: `--config`, `MEALIE_CONFIG`, else the default path above

## Usage

```sh
mealie app info                                  # server version and settings
mealie app logo --out logo.png                   # binary responses need --out (or a pipe)
mealie recipe list --search pasta --per-page 10
mealie tag list --all -o table                   # every page, as a table
mealie list item update ITEM_ID --checked        # tick a shopping list item
mealie --help                                    # all command groups
```

Status: `setup`, `config` and `app` are implemented; the other command groups are declared and being filled in
(see the work packages in [PLAN.md](PLAN.md)).

Global flags: `-o json|table|raw`, `--compact`, `--lang LOCALE`, `--timeout 30s`, `-v` (logs requests to stderr,
never bodies or keys).

Request bodies are given with `--data JSON`, `--data @file.json`, `--data -` (stdin) or `--file PATH`, plus field flags
where a command offers them. `update` commands read the current object, merge your changes and write it back;
`--replace` sends the body as given. Bulk and server wide destructive commands require `--yes`.

The full list of commands and the API operation behind each is in [docs/command-map.md](docs/command-map.md).

### Exit codes

| Code | Kind | Meaning |
|---|---|---|
| 0 | | success |
| 1 | `internal` | unexpected error, invalid `--data` JSON, I/O |
| 2 | `usage` | bad arguments, missing `--yes`, binary output to a terminal |
| 3 | `config` | no URL or API key configured |
| 4 | `auth` | HTTP 401 or 403 |
| 5 | `not_found` | HTTP 404 |
| 6 | `invalid` | HTTP 400, 409, 422 |
| 7 | `server` | HTTP 5xx |
| 8 | `network` | connection error or timeout |

Errors look like:

```json
{"error": {"status": 404, "kind": "not_found", "message": "Not Found", "detail": {"detail": "Recipe not found"}, "operation": "get_one_api_recipes__slug__get"}}
```

## Development

```sh
make test              # go vet, go test -race, command map check
make generate          # regenerate internal/mealie/client.gen.go from api/openapi.json
make check-generated   # fail if the committed client is stale
```

The API client is generated with oapi-codegen v2.8.2, pinned in `tools/go.mod` and run through `go generate`.
The generated file is committed so `go install` works without the generator.

To move to a new Mealie version: replace `api/openapi.json`, update `SpecVersion` in `internal/mealie/generate.go`,
run `make generate`, then `python3 scripts/command-map.py` (it reports new or removed operations) and map them in
`api/command-map.json`.

Implementation plan and conventions for contributors: [PLAN.md](PLAN.md).
