# Org-mode roadmap for zk (PoC to fuller support)

This roadmap builds on the current PoC (parsing + indexing + minimal LSP links)
and keeps changes incremental and low-risk.

## Current PoC status

- Parses `.org` files alongside `.md` (opt-in via `note.extensions`).
- Indexes title, filetags, file links, and body text for search.
- Minimal LSP support for `[[file:...]]` go-to-definition.

## Phase 1 — Stabilize the PoC (short)

- Add tesh fixtures and tests for mixed `.md`/`.org` notebooks.
- LSP: org-link completion (insert `[[file:...]]`).
- Documentation: update notes about `note.extensions` and org support.

## Phase 2 — Link IDs and properties

- Parse `:ID:` from property drawers and `#+ID:` (file-level).
- Index IDs so `[[id:...]]` links resolve.
- Add simple diagnostics for unknown `id:` targets.

## Phase 3 — Tags and headings

- Support heading tags (`* Heading :tag:`) as note tags or heading tags.
- Provide heading anchors for intra-note linking and go-to-definition.
- Optional: surface headings in LSP document symbols.

## Phase 4 — Better text extraction

- Convert org AST to plaintext for search (exclude drawers/source blocks).
- Keep snippets accurate for search highlights.

## Phase 5 — Interop and polish

- External processing hooks (org → markdown/html) for preview or export.
- Consistent link formatting for org in templates.
- Consider a format registry for future formats beyond org/markdown.
