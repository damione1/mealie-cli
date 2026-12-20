# mealie-cli implementation plan

Go CLI for the Mealie REST API. Binary name `mealie`, module `github.com/damione1/mealie-cli`.
Target API: Mealie v3.33.0 (`api/openapi.json`, OpenAPI 3.1.0, 200 paths, 288 operations, 60 tags, 267 schemas).

This document is the contract for the agents that build the CLI. Section 10 lists the work packages and
the files each one owns. The operation to command mapping lives in `api/command-map.json` (source of truth)
and is rendered to `docs/command-map.md` by `scripts/command-map.py`.

## 1. Goals and constraints

- Every one of the 288 operations is reachable through exactly one command (or a flag variant of one, see section 8).
- Commands are grouped by English nouns (`mealie recipe ...`, `mealie list ...`, `mealie admin ...`), never flat at the root.
- Primary users are AI agents running non-interactively: JSON on stdout, structured errors on stderr, stable exit
  codes, no prompts unless stdin is a terminal and a value is missing.
- CLI framework: `github.com/alecthomas/kong`.
- API client generated from `api/openapi.json`, reproducible with `make generate` (`go generate ./...`).
- Go 1.25 (installed toolchain is go1.25.2). Nothing may require Go 1.26 (see the pins in section 2).
- Public repository: no personal hostname, name or email anywhere. Examples use `https://mealie.example.com`.

## 2. Code generation

### Decision

Use **oapi-codegen v2.8.2** directly on the unmodified spec, with **github.com/oapi-codegen/runtime v1.8.0**.
No preprocessing or 3.1 to 3.0 downgrade step is needed. Commands call the low level `Client` methods and print
the raw response body; generated models are used for request parameters (path and query) and as optional typed
helpers for request bodies, never to decode responses.

### Verification (run in a scratch module, generated code not committed)

| Check | Result |
|---|---|
| oapi-codegen v2.9.0 (latest) | Generates, but requires go >= 1.26.0 and silently downloads a go1.26 toolchain. Rejected. |
| oapi-codegen v2.5.1, v2.6.0, v2.7.2 | Fail to load the spec: `cannot unmarshal number into field Schema.exclusiveMinimum of type bool` (3.1 numeric `exclusiveMinimum`). Rejected. |
| oapi-codegen v2.8.2 | Loads the 3.1 spec, generates 2.6 MB / ~66k lines in about 0.4 s. Runs with `GOTOOLCHAIN=local` on go1.25.2. |
| runtime v1.1.2 | Does not compile against v2.8.2 output (`runtime.StyleParamWithOptions` undefined). |
| runtime v1.9.x, v1.10.0 | Require go >= 1.26.0. |
| runtime v1.8.0 | `go build ./...` and `go vet ./internal/mealie/` clean with go1.25.2 and `GOTOOLCHAIN=local`. |
| Determinism | Two consecutive runs produce byte-identical output (same sha1). |
| Coverage | All 288 operationIds produce a `Client` method (393 methods including `WithBody` variants). The Go method name is the CamelCase of the operationId; `api/command-map.json` records it per operation. |
| `anyOf [T, null]` (698 string, 76 ref, 25 array, 22 number, 15 object, 13 integer) | Collapsed to `*T` pointers with `omitempty`. |
| Real unions (47 types, e.g. recipe list filters `categories`, `tags`, `foods`, ingredient `food`/`unit`, `QueryFilterJSONPart.value`) | Generated as `struct{ union json.RawMessage }` with `From*/As*` helpers. httptest check: two categories and one tag serialize as `categories=dinner&categories=quick-meals&tags=vegan&page=2`. Correct. |
| Typed response parsing (`ParseXxxResponse`) | Returns an error when a 200 body does not match the model (tested with an unexpected field type). Confirms that commands must not depend on typed responses. |
| Content types | 103 JSON bodies, 10 `multipart/form-data`, 1 `application/x-www-form-urlencoded` (`POST /api/auth/token`), 3 `text/event-stream` responses. All get a `WithBody(ctx, ..., contentType, io.Reader)` method. |

Known generator limitations and how the CLI handles them:

- `omitempty` on pointer fields means a typed struct cannot send an explicit `null` (needed to clear a field).
  Commands therefore build bodies as `map[string]any` (section 6) and send them through the `WithBody` methods.
- Untyped `anyOf` members become `interface{}` (for example `RecipeDraft.image`). Harmless with the map approach.
- `-Input`/`-Output` schema pairs from FastAPI become `RecipeDraftInput`/`RecipeDraftOutput` etc. Only relevant
  if a command chooses typed helpers.
- Method names are long (`GetAllApiHouseholdsCookbooksGet`). They are internal only; look them up in the
  `Go method` column of `docs/command-map.md`.

### Layout and reproducibility

- `api/openapi.json`: the spec, committed, updated only deliberately (new Mealie version).
- `api/oapi-codegen.yaml`: generator config (`package: mealie`, `generate: {models: true, client: true}`,
  `output-options: {skip-prune: true}`, `output: client.gen.go`).
- `tools/go.mod`: separate module that pins oapi-codegen v2.8.2 through a `tool` directive, so kin-openapi and the
  other generator dependencies stay out of the main `go.mod`. Verified working:
  `go tool -modfile=tools/go.mod oapi-codegen -config api/oapi-codegen.yaml api/openapi.json`.
- `internal/mealie/generate.go`: holds the directive below. `go generate` runs in the package directory, so every path
  is relative to `internal/mealie`, and the config's `output:` is relative to that directory too (`output: client.gen.go`).
  Note that `-o` on the command line does not override `output:` from the config. Verified in scratch with
  `GOTOOLCHAIN=local go generate ./...`: output lands in `internal/mealie/client.gen.go`, byte-identical to a direct run,
  and `go build` plus `go vet ./internal/mealie/` pass.

  ```go
  //go:generate go tool -modfile=../../tools/go.mod oapi-codegen -config ../../api/oapi-codegen.yaml ../../api/openapi.json
  ```
- `internal/mealie/client.gen.go`: **committed** (once the foundation lands) so that
  `go install github.com/damione1/mealie-cli/cmd/mealie@latest` works without a generator.
  `make check-generated` regenerates and fails on `git diff --exit-code`.
- `go.mod` declares `go 1.25` and no `toolchain` line newer than go1.25.x.

Upgrading Mealie: replace `api/openapi.json`, run `make generate`, run `python3 scripts/command-map.py`
(it fails on any new or removed operationId), map the new operations, implement, `make test`.

## 3. Package layout

```
cmd/mealie/main.go                 entry point: cli.Main(os.Args[1:]) and os.Exit
internal/mealie/                   generated client (client.gen.go, generate.go). Never edited by hand.
internal/config/                   config file, env, .env loading and precedence, atomic 0600 write
internal/cmdutil/                  shared command runtime (Env, request helpers, output, errors, pagination)
internal/testutil/                 httptest helpers for command tests
internal/cli/                      root kong struct, global flags, Main(), coverage test
internal/commands/app/             WP0: mealie app ...
internal/commands/setup/           WP0: mealie setup, mealie config ...
internal/commands/<pkg>/           one package per work package area (see section 10)
api/openapi.json                   spec
api/oapi-codegen.yaml              generator config
api/command-map.json               operation -> command contract (source of truth)
docs/command-map.md                rendered map (generated)
scripts/command-map.py             validator and renderer for the map
tools/go.mod, tools/go.sum         generator pin
Makefile                           generate, check-generated, build, test, vet, command-map
README.md
```

## 4. Kong wiring and the registration pattern

The tree shape is declared once, by the foundation, in `internal/cli/root.go`. Each top level field points at a
type that lives in a group package. The foundation creates every group package with an empty stub type, so the
root compiles from day one and no parallel agent ever edits `root.go`.

```go
type CLI struct {
    cmdutil.Globals

    Setup  setup.SetupCmd  `cmd:"" help:"Store server URL and API key in the config file."`
    Config setup.ConfigCmd `cmd:"" help:"Inspect the local configuration."`

    App      app.Cmd             `cmd:"" help:"Public server information."`
    Auth     account.AuthCmd     `cmd:"" help:"Login, logout, token refresh and OAuth endpoints."`
    Account  account.AccountCmd  `cmd:"" help:"The authenticated user: profile, password, API tokens."`
    User     account.UserCmd     `cmd:"" help:"Other users: favorites, ratings, profile image."`
    Recipe   struct {
        recipe.Cmd `embed:""`
        Comment  recipesocial.CommentCmd  `cmd:"" help:"Recipe comments."`
        Timeline recipesocial.TimelineCmd `cmd:"" help:"Recipe timeline events."`
        Share    recipesocial.ShareCmd    `cmd:"" help:"Recipe share tokens and shared recipes."`
    } `cmd:"" help:"Recipes."`
    Media    media.Cmd           `cmd:"" help:"Download images, assets and files."`
    Explore  explore.Cmd         `cmd:"" help:"Public, read only browsing of a group."`
    Food     catalog.FoodCmd     `cmd:"" help:"Foods."`
    Unit     catalog.UnitCmd     `cmd:"" help:"Units."`
    Label    catalog.LabelCmd    `cmd:"" help:"Multi purpose labels."`
    Tag      catalog.TagCmd      `cmd:"" help:"Recipe tags."`
    Category catalog.CategoryCmd `cmd:"" help:"Recipe categories."`
    Tool     catalog.ToolCmd     `cmd:"" help:"Recipe tools."`
    Mealplan planning.MealplanCmd `cmd:"" help:"Meal plans, rules and iCal feed."`
    List     planning.ListCmd    `cmd:"" aliases:"shopping" help:"Shopping lists and their items."`
    Cookbook planning.CookbookCmd `cmd:"" help:"Cookbooks."`
    Household household.Cmd      `cmd:"" help:"Current household, members, invites, webhooks, notifiers, actions."`
    Group    struct {
        group.Cmd `embed:""`
        AI groupai.Cmd `cmd:"" name:"ai" help:"Group AI providers, prompts and settings."`
    } `cmd:"" help:"Current group, members, preferences, reports, migrations."`
    Admin    admin.Cmd           `cmd:"" help:"Server administration (admin token required)."`
}
```

The `embed` plus sibling sub-command pattern was verified with kong v1.17.0: `mealie recipe list` (from the embedded
struct) and `mealie recipe comment add` (from another package) both parse and show in `mealie recipe --help`.
Rule: an embedded `Cmd` must not declare fields named like the siblings (`Comment`, `Timeline`, `Share`, `AI`).

Every leaf command:

```go
type GetCmd struct {
    Slug string `arg:"" help:"Recipe slug."`
}

func (c *GetCmd) OperationIDs() []string { return []string{"get_one_api_recipes__slug__get"} }

func (c *GetCmd) Run(env *cmdutil.Env) error {
    resp, err := env.Client().GetOneApiRecipesSlugGet(env.Ctx, c.Slug, nil)
    return env.Print(resp, err)
}
```

- `OperationIDs()` is mandatory on every API backed leaf (`cmdutil.Operation` interface). Variant commands return
  more than one id. Local commands (`setup`, `config ...`) implement `cmdutil.Local` instead.
- `Run(env *cmdutil.Env) error` receives the shared runtime through `kong.Bind`. Nothing else is global.
- The `usage` column of `api/command-map.json` is authoritative for arguments. As a default, path parameters are
  positional `arg:""` fields in path order, with these exceptions shown in the map: `explore` takes `--group` and
  `admin ai` takes `--group-id` as flags, and some body or file inputs are positional (`<url>`, `<file>`, `<name>`, `<text>`).
  Query parameters are flags named in kebab case from the spec name (`perPage` -> `--per-page`).
  Kong behaviour verified with v1.17.0 in scratch: `mealie list list` and `mealie shopping list` both resolve; a
  `required:"" env:"MEALIE_GROUP_SLUG"` flag on the `explore` node is enforced and can come from the environment.

## 5. Configuration and authentication

### Sources and precedence (highest first)

1. Global flags `--url`, `--api-key`.
2. Environment variables `MEALIE_URL`, `MEALIE_API_KEY`.
3. A `.env` file: `./.env` in the working directory if present, or the path given by `--env-file` / `MEALIE_ENV_FILE`.
   Only `MEALIE_*` keys are read, and they never override variables already set in the environment
   (`github.com/joho/godotenv`, read with `godotenv.Read`, not `Load` into the process).
4. Config file: `$MEALIE_CONFIG` or `--config`, else `$XDG_CONFIG_HOME/mealie-cli/config.yaml`, else
   `~/.config/mealie-cli/config.yaml`. `os.UserConfigDir` is deliberately not used because on macOS it returns
   `~/Library/Application Support`.

Config file format (YAML, `gopkg.in/yaml.v3`):

```yaml
url: https://mealie.example.com
api_key: <token>
```

The directory is created with mode 0700 and the file is written atomically (temp file in the same directory,
chmod 0600, rename). On load, a file readable by group or others produces a warning on stderr, not an error.
URL normalization: trim trailing `/`, strip a trailing `/api` if the user pasted it, require http or https.

### setup

```
mealie setup [--url URL] [--api-key KEY | --api-key-stdin] [--no-verify] [--config PATH]
```

- Non-interactive when both values come from flags, `--api-key-stdin`, or the environment. Agents run
  `printf '%s' "$TOKEN" | mealie setup --url https://mealie.example.com --api-key-stdin`.
- Interactive only for missing values and only when stdin is a terminal: prompts for the URL (showing the current
  value as default) and the API key with hidden input (`golang.org/x/term`). With no terminal and a missing value it
  exits 2 with a JSON error naming the missing flag.
- Verification (skipped by `--no-verify`): `GET /api/app/about` (server version) then `GET /api/users/self`
  (token validity). A version different from the spec version is a warning, not a failure. On 401 nothing is written.
- Output: `{"config_path": "...", "url": "...", "user": {"username": "...", "admin": true}, "server_version": "v3.33.0"}`.
- `mealie config show` prints the effective configuration and the source of each value, API key masked
  (first 4 characters then `***`). `mealie config path` prints the config file path.

### Authentication on requests

`cmdutil.Env.Client()` builds `mealie.NewClient(url, mealie.WithRequestEditorFn(...))` lazily, adding
`Authorization: Bearer <api_key>` and `Accept-Language` (global `--lang`, optional). Public operations still send the
token when one is configured (harmless). A missing URL fails with exit code 3 and a hint to run `mealie setup`. A
missing key fails only for operations marked `token` in the command map; `cmdutil` exposes `env.RequireAuth()`.
`mealie auth login` (`POST /api/auth/token`, form encoded) prints the returned token; it never writes the config.

## 6. Request conventions

- **Bodies.** Every command with a request body accepts `--data JSON` (`--data @file.json` and `--data -` for stdin
  also work) and `--file PATH` as an alias of `--data @PATH`. The body starts as that object (or `{}`), then each
  explicitly set field flag overwrites its key (pointer typed flags so "unset" and "zero" differ). The result is
  sent with the `WithBody` method and `application/json`. Field flags cover the common fields only (for example
  `recipe create --name`, `list item create --list-id --note --quantity --food-id --unit-id`).
- **Updates.** `update` commands that map to a full replace `PUT` do read, merge, write by default: GET the current
  object, deep merge `--data` and flags, PUT the result. `--replace` sends the body as given without the GET. Bulk
  `update-many` commands always send the body as given. Where the spec has no single item GET for the resource
  (`user update`, `account password update`, `group ai prompt update`, `admin ai prompt update`, `group|household
  preferences update`, `household permissions set`, `list label-settings`), the command sends the body as given; for
  preferences the current object can be fetched with the matching `get` and passed back with `--data`.
- **Multipart** (10 operations: recipe image and asset upload, zip import, AI import, timeline image, user image,
  group migration, backup upload, admin AI debug): `cmdutil.Multipart` builds the body from file arguments and string
  fields; the form field names come from the spec schemas.
- **Form encoded**: `auth login` only, via `cmdutil.Form`.
- **Server sent events** (3 operations, selected with `--stream`): `cmdutil.StreamSSE` prints one JSON object per
  event on stdout (NDJSON: `{"event": "...", "data": <parsed JSON or string>}`) and exits non zero if the stream
  reports an error event.
- **Binary downloads.** The spec declares no binary response types (file endpoints show `{}` or an empty JSON schema),
  so `cmdutil.Print` decides by the response `Content-Type`: anything not JSON is treated as a file. Commands whose
  usage shows `[--out FILE]` (recipe export get and pdf, recipe share zip, cookbook pdf, mealplan ical feed, app logo,
  all `media` commands) accept `--out FILE` which writes the body and prints `{"path": ..., "bytes": ..., "content_type": ...}`;
  `--out -` streams to stdout. Without `--out`, binary goes to stdout only when stdout is not a terminal, else exit 2.
- **File tokens.** `admin backup get` returns a `FileTokenResponse` (JSON) and `recipe bulk export-download` returns
  JSON too; the file itself is fetched with `mealie media download --token TOKEN --out FILE` (`GET /api/utils/download`).
  These two commands print the JSON and do not take `--out`.
- **Pagination.** List commands embed `cmdutil.PageFlags`: `--page`, `--per-page`, `--order-by`,
  `--order-direction`, `--order-by-null-position`, `--query-filter`, `--pagination-seed` where the operation has them,
  plus `--all` which loops pages and prints one object `{"total": N, "items": [...]}`.
- **Explore** commands take the group slug from a required flag on the `explore` node:
  `mealie explore --group SLUG recipe list` (env `MEALIE_GROUP_SLUG`). `admin ai ...` takes `--group-id` likewise.
- **Destructive guard.** Operations that destroy data in bulk or server wide require `--yes` (never a prompt):
  `recipe bulk delete`, `recipe bulk export-purge`, `admin backup restore`, `admin backup delete`,
  `admin maintenance clean-*`, `admin group|household|user delete`, `list item delete-many`. Single item deletes in user
  space do not need it.

## 7. Output and errors

- stdout carries only the result. Default `--output json`: the server body re-indented with `json.Indent` (field order
  and unknown fields preserved, no decode into structs). `--compact` prints one line. A 2xx with an empty body prints
  `{"ok": true, "status": 204}`.
- `--output table`: available where a command registers columns (`cmdutil.Columns{"id", "slug", "name"}`, dotted
  paths allowed). For paginated responses the `items` array is tabulated. Commands without columns fall back to JSON
  and print a one line notice on stderr. Required for the common list commands (recipe, food, unit, label, tag,
  category, tool, list, list item, mealplan, cookbook), optional elsewhere.
- `--output raw` prints the body bytes untouched.
- Errors go to stderr as one JSON object and set the exit code:

```json
{"error": {"status": 404, "kind": "not_found", "message": "Not Found", "detail": {"detail": "Recipe not found"}, "operation": "get_one_api_recipes__slug__get"}}
```

| Exit | kind | Meaning |
|---|---|---|
| 0 | | success |
| 1 | `internal` | unexpected error, bad JSON in `--data`, I/O |
| 2 | `usage` | kong parse error, missing argument, missing `--yes`, binary to terminal |
| 3 | `config` | no URL or API key configured, unreadable config |
| 4 | `auth` | HTTP 401 or 403 |
| 5 | `not_found` | HTTP 404 |
| 6 | `invalid` | HTTP 400, 409, 422 (FastAPI validation detail passed through in `detail`) |
| 7 | `server` | HTTP 5xx |
| 8 | `network` | connection error, TLS error, timeout (`--timeout`, default 30s) |

- `--verbose` logs `METHOD URL -> STATUS (duration)` to stderr, Authorization redacted. Never log bodies or keys.

## 8. Command tree

Full table: `docs/command-map.md` (288 rows: command, HTTP method and path, operationId, Go method, work package,
auth). Summary of the top level groups:

| Group | Contents | Ops |
|---|---|---|
| `setup`, `config` | local configuration | 0 |
| `app` | public server info, theme, logo | 4 |
| `auth` | login, refresh, logout, OAuth, reverse proxy | 8 |
| `account` | authenticated user: show, favorites, ratings, password, register, API tokens | 10 |
| `user` | other users by id: update, image, favorites, ratings | 7 |
| `recipe` | CRUD, patch, duplicate, last-made, `import`, `image`, `asset`, `export`, `bulk`, `parse`, `comment`, `timeline`, `share` | 56 |
| `media` | recipe images, assets, timeline images, user images, validate, token download | 6 |
| `explore` | public group browsing: recipe, food, tag, category, tool, label, cookbook, household | 17 |
| `food`, `unit`, `label` | CRUD, merge, empty, seed | 22 |
| `tag`, `category`, `tool` | CRUD, empty, get-by-slug, merge | 24 |
| `mealplan` | CRUD, today, random, reorder, `rule`, `ical` | 17 |
| `list` (alias `shopping`) | shopping lists, recipe ingredients, label settings, `item` | 17 |
| `cookbook` | CRUD, update-many, pdf | 7 |
| `household` | show, members, stats, preferences, permissions, `invite`, `webhook`, `notifier`, `action` | 29 |
| `group` | show, members, preferences, storage, `household`, `report`, migrate, `ai` (provider, prompt, settings) | 23 |
| `admin` | `about`, `backup`, `debug`, `email`, `maintenance`, `group`, `household`, `user`, `ai` | 41 |

Naming rules:

- Verbs: `list`, `get`, `create`, `update` (PUT, read merge write), `patch` (PATCH), `delete`, plus
  `*-many` for collection level bulk operations, `empty` for the "unused" listings, `get-by-slug`, `merge`,
  `seed`, `test`, `show` for singletons about "me" (`account show`, `household show`, `group show`).
- Shopping lists keep the requested `list` noun, so listing them is `mealie list list` (also `mealie shopping list`).
  Kong handles a leaf named like its parent without ambiguity.
- Flag variants (one command, several operations): `recipe import url|html|ai --stream` (3 SSE endpoints),
  `recipe comment list --recipe SLUG` (per recipe endpoint), `group ai provider test [<provider-id>]`
  (unsaved config test versus saved provider test).
- Endpoints that are browser flows rather than API calls (`auth oauth login`, `auth oauth callback`,
  `auth reverse-proxy`) are still mapped for completeness; they print the response (usually a redirect location) and
  set `CheckRedirect` to not follow redirects.
- `group ai provider` has no list operation in the spec; providers are listed through `group ai settings get`.

## 9. Testing

- No real server. `internal/testutil` provides:
  - `testutil.Server(t)`: an `httptest.Server` with an expectation API:
    `srv.Expect("GET", "/api/recipes/pasta").Query("perPage", "10").JSONBody(...).Reply(200, fixture)`;
    unexpected requests fail the test, unmet expectations fail at cleanup; captures request bodies, headers, multipart parts.
  - `testutil.Run(t, cmd any, srv, args...) (stdout, stderr string, exit int)`: parses `args` with kong against a
    minimal wrapper of `cmd` (a group struct such as `&catalog.TagCmd{}`) plus `cmdutil.Globals`, binds an `Env`
    pointing at `srv.URL` with a test API key. No import of `internal/cli`, so group packages can test in package
    without import cycles.
  - JSON fixture helpers (`testutil.Fixture(t, "testdata/recipe.json")`), golden comparison with `-update`.
- Per work package minimum: for every operation, one test asserting method, path, query, Authorization header,
  body (for writes) and stdout; plus error mapping for one 404 and one 422 per package; pagination `--all` and
  `--output table` where applicable; multipart field names; SSE NDJSON output; `--out` binary writing.
- `internal/config` tests: precedence matrix (flag, env, .env, file), `.env` not overriding env, 0600/0700 modes,
  atomic write, URL normalization, XDG path resolution (using `t.Setenv` and `t.TempDir`).
- `internal/cli/coverage_test.go` (foundation): walks the kong model, collects `OperationIDs()` of every leaf and compares
  with `api/command-map.json`: each operationId implemented exactly once, at the mapped command path, by a type in the
  mapped package. One subtest per work package (`go test ./internal/cli -run 'TestCoverage/WP3'`). A work package
  whose packages implement zero operations is skipped (still a stub), a partially implemented one fails. After all
  merges no subtest may skip.
- `make test` runs `go vet ./...`, `go test -race ./...`, `python3 scripts/command-map.py --check`.
- Optional, not in the plan's scope: a manual smoke test script against a disposable Mealie container.

## 10. Work packages

Sequencing: **WP0** first (alone). Then **WP1 to WP7 in parallel**. Then **WP8** (small integration pass).

Ownership rules for the parallel phase:

- A WP only creates or edits files under the paths it owns. Anything else is read only.
- `go.mod`, `go.sum`, `internal/cli/`, `internal/cmdutil/`, `internal/testutil/`, `internal/config/`, `internal/mealie/`,
  `api/`, `docs/command-map.md`, `scripts/`, `Makefile`, `README.md` are frozen during the parallel phase. If a WP
  needs a shared helper it writes a local unexported one in its own package and notes it for WP8.
- No new module dependencies in WP1 to WP7 (WP0 adds all of them).
- Each agent works in its own git worktree or clone (for example `git worktree add ../mealie-cli-wp3 main`), never in
  a shared working tree: a shared tree races on the git index, and `go build ./...` would see other agents'
  half-written packages.
- Each WP commits only its own paths, then `git pull --rebase origin main` and pushes, retrying the rebase and push
  if the push is rejected because another WP landed first. File sets are disjoint, so rebases do not conflict.
  Commit messages are plain, without AI attribution or trailers.
- Done means: `go build ./...`, `go vet ./...`, `go test ./internal/commands/<pkg>/...` and
  `go test ./internal/cli -run 'TestCoverage/WPn'` all pass.

### WP0: Foundation (sequential, before everything else)

Owns: `go.mod`, `go.sum`, `tools/`, `Makefile`, `.gitignore`, `cmd/mealie/`, `api/oapi-codegen.yaml`,
`internal/mealie/`, `internal/config/`, `internal/cmdutil/`, `internal/testutil/`, `internal/cli/`,
`internal/commands/app/`, `internal/commands/setup/`, `README.md`, plus a stub file
`internal/commands/<pkg>/cmd.go` for every package listed in WP1 to WP7 (each WP then owns and replaces its stubs).

Deliverables:

1. `go.mod` (`go 1.25`) with kong v1.17.0, oapi-codegen runtime v1.8.0, yaml.v3, godotenv, x/term; `tools/go.mod` with
   oapi-codegen v2.8.2; generated and committed `internal/mealie/client.gen.go`; Makefile targets `generate`,
   `check-generated`, `build`, `test`, `vet`, `command-map`.
2. `internal/config` (section 5), `internal/cmdutil` (Env, Globals, Operation/Local interfaces, Print, error mapping and
   exit codes, PageFlags with `--all`, body builder for `--data`/`--file`/field flags, read merge write helper,
   Multipart, Form, StreamSSE, binary `--out` writer, Columns and table printer, `--yes` guard), `internal/testutil`.
3. `internal/cli/root.go` with the full tree of section 4 pointing at stubs, `Main()` (kong options: name, description,
   `kong.UsageOnError`, `kong.Bind(env)`, exit code mapping), `coverage_test.go`.
4. `mealie setup`, `mealie config show|path`, and the example group `mealie app` (4 operations, including a binary
   download for `app logo`) with full tests. This is the reference implementation the parallel agents copy.
5. README (install, setup for humans and agents, env vars, output and exit codes, a few examples with
   `https://mealie.example.com`).

### WP1: Recipes core (38 operations)

Owns: `internal/commands/recipe/`.
Commands: `recipe list|get|create|update|patch|update-many|patch-many|delete|duplicate|last-made|suggest`,
`recipe import url|urls|html|zip|ai|test-url` (with `--stream` variants), `recipe image upload|scrape|delete`,
`recipe asset upload|add-url`, `recipe export formats|get|pdf`, `recipe bulk tag|categorize|settings|delete|export|export-list|export-download|export-purge`,
`recipe parse ingredient|ingredients`.
Notes: `recipe list` exposes the union filters (`--category`, `--tag`, `--tool`, `--food`, `--household`, repeatable,
accepting ids or slugs) and `--search`, `--cookbook`, `--require-all-*`. `recipe update` is read merge write on
`GET /api/recipes/{slug}`; `recipe patch` sends the given fields only. Must not declare sub-commands named
`comment`, `timeline` or `share`.

### WP2: Recipe social, media and explore (41 operations)

Owns: `internal/commands/recipesocial/`, `internal/commands/media/`, `internal/commands/explore/`.
Commands: `recipe comment ...` (6), `recipe timeline ...` (6), `recipe share ...` (6, share tokens plus public
shared recipe and zip), `media ...` (6, all binary downloads), `explore --group SLUG ...` (17, read only, public).

### WP3: Catalog: foods, units, labels, tags, categories, tools (46 operations)

Owns: `internal/commands/catalog/`.
Commands: `food|unit|label|tag|category|tool` with `list|get|create|update|delete`, plus `empty`, `merge`,
`get-by-slug` (organizers), `food seed`, `unit seed` (`/api/groups/seeders/*`, `--locale`).
Notes: highly repetitive; a package local generic CRUD builder is encouraged. Table columns for every `list`.

### WP4: Planning and shopping (41 operations)

Owns: `internal/commands/planning/`.
Commands: `mealplan list|get|create|update|delete|today|random|reorder`, `mealplan rule ...` (5),
`mealplan ical get-token|create-token|delete-token|feed`, `list list|get|create|update|delete|label-settings|add-recipes|add-recipe|remove-recipe`,
`list item list|get|create|create-many|update|update-many|delete|delete-many`, `cookbook list|get|create|update|update-many|delete|pdf`.
Notes: `mealplan list` gets `--start-date`/`--end-date`; `list item create` gets agent friendly flags
(`--list-id`, `--note`, `--quantity`, `--food-id`, `--unit-id`, `--checked`); `list item update --checked` is the
expected way to tick items, so it must work through read merge write.

### WP5: Household and group (41 operations)

Owns: `internal/commands/household/`, `internal/commands/group/`.
Commands: `household show|members|stats|recipe|preferences get|update|permissions set`, `household invite list|create|email`,
`household webhook ...` (7), `household notifier ...` (6), `household action ...` (6),
`group show|members|member|storage|preferences get|update|migrate`, `group household list|get`, `group report list|get|delete`.
Notes: `group.Cmd` must not declare a field named `AI` (owned by WP6 through the root).

### WP6: Identity and group AI (36 operations)

Owns: `internal/commands/account/`, `internal/commands/groupai/`.
Commands: `auth login|refresh|logout|reverse-proxy`, `auth oauth login|callback|native-config|native-token`,
`account show|favorites|ratings|rating|register`, `account password update|forgot|reset`, `account token create|delete`,
`user update|image`, `user favorite list|add|remove`, `user rating list|set`,
`group ai settings get|update`, `group ai provider get|create|update|delete|test`, `group ai prompt list|update|delete`.
Notes: `auth login` takes the password from `--password-stdin` only (no plain flag); `account token create` prints the
new token once and suggests `mealie setup --api-key-stdin`; redirect endpoints must not follow redirects.

### WP7: Admin (41 operations)

Owns: `internal/commands/admin/`.
Commands: `admin about info|check|stats`, `admin backup list|get|create|upload|delete|restore`, `admin debug ai`,
`admin email check|test`, `admin maintenance summary|storage|clean-images|clean-recipe-folders|clean-temp`,
`admin group|household|user list|get|create|update|delete`, `admin user reset-token|unlock`,
`admin ai prompt list|update|delete`, `admin ai provider get|create|update|delete` (all `--group-id`).
Notes: `--yes` guard on restore, deletes and clean commands; `admin backup get` returns a file token (JSON), the
backup itself is downloaded with `media download` (WP2).

### WP8: Integration pass (sequential, after WP1 to WP7)

Owns: everything. Removes the "skip if stub" behaviour from the coverage test (all WPs must be complete), promotes
duplicated local helpers into `cmdutil` where at least two packages wrote the same thing, adds per group examples to the
README, runs `make check-generated test`, and verifies `mealie --help` for every group reads consistently.

## 11. Risks and open points

- **Go 1.26 drift.** Current oapi-codegen (v2.9.0) and runtime (v1.9+) need Go 1.26. Pins must not be bumped while the
  project targets 1.25, and `GOTOOLCHAIN=local` is recommended in the Makefile so an accidental bump fails loudly
  instead of downloading a toolchain.
- **Spec accuracy.** FastAPI specs often under-describe responses (empty schema for 200, file responses declared as
  JSON). Printing raw bodies sidesteps this, but binary detection must rely on the response `Content-Type`, not on the spec.
- **Validation of request shapes.** The CLI does not validate bodies locally; the server's 422 detail is the feedback
  loop (exit 6 with `detail`). Good for agents, but field flag names must be checked against the spec schemas by
  each WP to avoid silent typos.
- **Read merge write races.** `update` does GET then PUT; concurrent edits can be lost. Acceptable for a CLI;
  `--replace` and `patch` exist for callers that care.
- **Generated file size.** 2.6 MB in git, regenerated on spec updates only. Large diffs on Mealie upgrades are expected.
- **Endpoints needing a browser** (OAuth login and callback, reverse proxy login) are mapped but of little practical use
  from a CLI.
- **Admin coverage in tests only.** Without a real server, admin and destructive commands are validated against
  httptest only. A manual smoke test against a throwaway Mealie instance before the first release is advised.
- **`mealie list list`.** Reads oddly but was the requested noun; the `shopping` alias gives a clearer spelling.
