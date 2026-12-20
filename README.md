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

Commands are grouped by noun: `mealie <group> <command>`. Run `mealie --help`, `mealie <group> --help` or
`mealie <group> <command> --help` for every flag. The examples below use placeholder ids and slugs.

### Server and configuration

```sh
mealie app info                                  # server version and settings
mealie app logo --out logo.png                   # binary responses need --out (or a pipe)
mealie config show                               # effective URL and masked key, with their sources
```

### Authentication and account

```sh
printf '%s' "$PASSWORD" | mealie auth login --username cook --password-stdin   # prints a token, saves nothing
mealie account show                              # the authenticated user
mealie account favorites
mealie account token create ci-agent             # prints the new API token once
mealie account password forgot --email cook@example.com
mealie user rating set USER_ID pasta-carbonara --rating 5 --favorite
mealie user favorite list USER_ID
```

### Recipes

```sh
mealie recipe list --search pasta --per-page 10
mealie recipe list --tag quick --tag vegan --require-all-tags -o table
mealie recipe get pasta-carbonara
mealie recipe create --name "Pasta carbonara"    # prints the new slug
mealie recipe patch pasta-carbonara --rating 5 --total-time "30 minutes"
mealie recipe update pasta-carbonara --data @recipe.json   # read, merge, write
mealie recipe import url https://recipes.example.com/carbonara --include-tags
mealie recipe import url https://recipes.example.com/carbonara --stream   # NDJSON progress events
mealie recipe import html --html @page.html --source-url https://recipes.example.com/carbonara
mealie recipe image upload pasta-carbonara photo.jpg
mealie recipe export pdf pasta-carbonara --out carbonara.pdf
mealie recipe parse ingredient "2 cups flour"
mealie recipe bulk delete --recipe old-recipe --recipe older-recipe --yes
mealie recipe last-made pasta-carbonara
```

Comments, timeline events and share tokens:

```sh
mealie recipe comment list --recipe pasta-carbonara
mealie recipe comment create --recipe-id RECIPE_ID --text "Less salt next time"
mealie recipe timeline create --recipe-id RECIPE_ID --subject "Cooked for friends" --event-type info
mealie recipe share create --recipe-id RECIPE_ID
mealie recipe share zip SHARE_TOKEN --out carbonara.zip
```

### Media downloads

```sh
mealie media recipe-image RECIPE_ID original.webp --out carbonara.webp
mealie media recipe-asset RECIPE_ID notes.pdf --out notes.pdf
mealie media download --token FILE_TOKEN --out backup.zip   # tokens come from admin backup get or recipe bulk export-download
```

### Public browsing (explore)

`explore` reads a group's public content without an API key. The group slug is a flag on `explore` or
`MEALIE_GROUP_SLUG`.

```sh
mealie explore --group home recipe list --search soup
mealie explore --group home recipe get pasta-carbonara
mealie explore --group home cookbook list
```

### Foods, units, labels, tags, categories and tools

```sh
mealie food list --search tomato --all -o table
mealie food create --name tomato --plural-name tomatoes
mealie food merge --from DUPLICATE_ID --to KEEP_ID
mealie food seed --locale en-US
mealie unit create --name gram --abbreviation g --use-abbreviation
mealie label create --name Produce --color "#4caf50"
mealie tag list --all -o table                   # every page, as a table
mealie tag get-by-slug quick
mealie category empty                            # categories without recipes
mealie tool create --name "Dutch oven"
```

### Meal plans, shopping lists and cookbooks

```sh
mealie mealplan today
mealie mealplan list --start-date 2026-01-05 --end-date 2026-01-11 -o table
mealie mealplan create --date 2026-01-05 --entry-type dinner --recipe-id RECIPE_ID
mealie mealplan rule create --day monday --entry-type dinner --query-filter-string 'tags.slug IN ["quick"]'
mealie mealplan ical feed ICAL_TOKEN --out mealplan.ics
mealie list list -o table                        # shopping lists (also: mealie shopping list)
mealie list create --name Groceries
mealie list add-recipe LIST_ID RECIPE_ID
mealie list item create --list-id LIST_ID --note "Parmesan" --quantity 1
mealie list item update ITEM_ID --checked        # tick a shopping list item
mealie list item delete-many --id ITEM_ID --id OTHER_ITEM_ID --yes
mealie cookbook create --name "Weeknight dinners" --public --query-filter-string 'tags.slug IN ["quick"]'
mealie cookbook pdf weeknight-dinners --out cookbook.pdf
```

### Household

```sh
mealie household show
mealie household members --all -o table
mealie household preferences get
mealie household invite create --uses 1
mealie household webhook create --name "Meal plan" --target-url https://hooks.example.com/mealplan --scheduled-time 08:00
mealie household notifier list
mealie household action create --title "Send to tablet" --target-url https://kitchen.example.com/open --action-type link
```

### Group and group AI

```sh
mealie group show
mealie group members
mealie group household list
mealie group report list --report-type migration
mealie group migrate export.zip --type mealie_alpha
mealie group ai settings get                     # also lists the providers
printf '%s' "$OPENAI_KEY" | mealie group ai provider create --name openai --model gpt-4o --key-stdin
mealie group ai provider test PROVIDER_ID
mealie group ai prompt list
```

### Administration (admin token required)

```sh
mealie admin about info
mealie admin about stats
mealie admin backup list
mealie admin backup create
mealie admin backup restore BACKUP_FILE_NAME --yes
mealie admin maintenance summary
mealie admin maintenance clean-temp --yes
mealie admin user list --all -o table
printf '%s' "$NEW_PASSWORD" | mealie admin user create --username cook --email cook@example.com --password-stdin
mealie admin user unlock --force
mealie admin email test --to cook@example.com
mealie admin ai --group-id GROUP_ID prompt list
```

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
