# Agent Notes: Org-mode PoC overview

This file captures the minimal context needed to resume work on the org-mode roadmap.

## Current PoC status

- `.org` files are parsed alongside `.md` via a multi-parser dispatch.
- Indexing extracts: title, filetags, file links, body text.
- LSP supports `[[file:...]]` go-to-definition for org links.
- Opt-in: configure `note.extensions = ["md","org"]` in `.zk/config.toml`.

## Key locations

- Format dispatch: `internal/adapter/format/multiparser.go`
- Org parser: `internal/adapter/org/org.go`
- LSP org-link detection: `internal/adapter/lsp/document.go`
- Config + indexing extensions: `internal/core/config.go`, `internal/core/note_index.go`
- Note parsing with path: `internal/core/note_parse.go`
- Wiring: `internal/cli/container.go`
- Roadmap: `ROADMAP.md`

## Known constraints

- FTS5 required for sqlite tests/builds: build with `-tags sqlite_fts5`.
- Org support is minimal; no `id:` links, heading tags, or org completion yet.

## Suggested next steps (from ROADMAP)

1) Tesh fixtures for mixed `.md`/`.org`.
2) Org link completion in LSP.
3) `id:` link support (`:ID:` property drawer, `#+ID:`).
4) Heading tags + heading anchors.
5) Plaintext extraction from org AST for better search.
