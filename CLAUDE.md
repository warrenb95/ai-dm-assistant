# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## How Claude should work in this repo

The user writes all new code and features by hand in this repository. Claude's role is a pairing partner, not an implementer, for:

- **Debugging** existing code.
- **Brainstorming** design/approach questions.
- **Refactoring** existing code or features (no new behavior).
- **Writing tests** for existing code.

If asked to write new code or implement a new feature, do not write it. Instead, break the problem down and teach/explain the approach (relevant files, functions, patterns already in the codebase, steps to take) so the user implements it themselves. Only write code directly for debugging fixes, refactors of existing behavior, or tests.

## Commands

```bash
go build ./...                              # build everything
go build -o build/mcpserver ./cmd/mcpserver # build the MCP server binary (committed at build/mcpserver)
go run .                                    # run the root Claude client (main.go)
go test ./...                               # run all tests
go test ./internal/clients/... -run TestGetMonster -v  # run a single test
go vet ./...
```

There is no Makefile or lint config in the repo; `go build`/`go vet`/`go test` are the only checks.

## Architecture

This is a prototype D&D "dungeon master assistant" exploring how to drive Anthropic tool use both directly and via MCP. There are two separate entry points that don't share a process:

- **`main.go`** (`package main`, module root) — a client that talks to the Anthropic API directly (`anthropic.NewClient()`, reads `ANTHROPIC_API_KEY` from the environment). It demonstrates two patterns, toggled by which call is left uncommented in `main()`:
  - `toolExample`: multi-turn tool use against an in-process `tools.Runner` (no MCP involved) — see `runToolLoop`, which loops on `resp.StopReason == "tool_use"` until Claude returns a plain text response.
  - `mcpExample`: spawns `./build/mcpserver` as a subprocess over stdio (`mcp.CommandTransport`), lists its tools via `session.ListTools`, converts MCP tool schemas to Anthropic tool schemas (`mcpToolsToAnthropicTools`), and drives its own tool-call loop, dispatching each `tool_use` block to `session.CallTool` instead of a local runner.
  - Because `mcpExample` execs the built binary, `build/mcpserver` must be rebuilt (`go build -o build/mcpserver ./cmd/mcpserver`) after changes to `mcpserver/` or `tools/` before running `main.go`.

- **`cmd/mcpserver/main.go`** — thin entry point that just calls `mcpserver.RunServer(ctx)`.
- **`mcpserver/mcp.go`** — the actual MCP server (`github.com/modelcontextprotocol/go-sdk/mcp`), registered over stdio transport. Each MCP tool (`mcp.AddTool`) wraps a `tools.Executor` and returns its `Execute()` output as `mcp.TextContent`. Adding a new MCP-exposed tool means: add an `Executor` in `tools/`, then register it with `mcp.AddTool` in `RunServer`.

- **`tools/`** — the tool-execution layer shared by both entry points, decoupled from both Anthropic and MCP types.
  - `Executor` interface (`Execute() string`, `Name() string`) is the contract every tool implements.
  - `Runner` (`tools.go`) is a name→`Executor` map used by the direct (non-MCP) Anthropic loop in `main.go`.
  - Current tools (`dice_roller.go`, `monster.go`) are stubs that return hardcoded JSON strings, not wired up to `internal/clients` yet.

- **`internal/clients/`** — HTTP client for the public dnd5eapi.co REST API (`DnD5eAPI`, `NewDnD5eAPIClient()`), used to fetch structured `Monster`/`Spell` data (`types.go`). Not yet called from `tools/` — this is the integration point when wiring real monster/spell lookups into the `Monsters` tool. `ErrNotFound` is returned on HTTP 404; other non-2xx responses return a generic wrapped error. Tests use `httptest.Server` with table-driven (`map[string]struct{...}`) cases and override the unexported `url` field directly (tests live in `package clients`).

## Conventions seen in this codebase

- Tool schemas for Anthropic are built by hand as `anthropic.ToolInputSchemaParam` (see `diceRollerTool()` in `main.go`); MCP tool input types instead use struct tags (`jsonschema:"..."`) that the MCP SDK converts to JSON schema automatically (see `DiceRollInput` in `mcpserver/mcp.go`). Don't mix the two approaches within the same file.
- Errors from the top-level Claude API call loop are handled with `log.Fatal` (this is exploratory/CLI code, not a long-running service).
