## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

When to use it:
- Use the graph for broad questions ("how does X work", "what depends on Y", "where is Z used across layers"). It links Go packages in `internal/` to the Svelte UI in `frontend/`, `docs/` and `refatoracao/`, which grep cannot.
- Skip it when you already know the file or symbol to change: read/grep directly.

Which command (cheapest first):
- `graphify def NAME` / `callers NAME` / `callees NAME` / `chain FROM TO`: terse file:line lookups.
- `graphify explain "X"` (one concept + neighbors), `graphify path "A" "B"` (how two things connect), `graphify affected "X"` (impact of a change).
- `graphify query "<question>"`: BFS, widest and noisiest. Defaults in `.graphifyrc` (budget 3000, depth 2). Use `--seed <node>` to start from a known node instead of keyword matches.
- `graphify-out/GRAPH_REPORT.md`: only for broad architecture review. Community names are auto-generated and may be imprecise.

Keeping it current:
- Git hooks (`graphify hook install`, per clone, lives in `.git/hooks/`) run the AST-only update on commit, checkout, merge and rewrite. For uncommitted code changes, run `graphify update .` (AST-only, free).
- Semantic (docs) re-extraction is rare and uses Gemini: `graphify extract . --token-budget 15000`. Keep the same backend between runs: switching models trips the shrink guard. Pass `--allow-partial` only after reviewing which nodes would be dropped.
- Required tool install: `uv tool install --force "graphifyy[sql,gemini]"` (`--force` drops any extra not listed).
- Scope is set by `.graphifyignore` (agent tooling and temp files are excluded). `graphify-out/` is not versioned.

Hooks:
- `.claude/hooks/graphify-hint.py` gives one hint per session on broad searches only. Do not run `graphify claude install`: it would overwrite this section and replace the hint hook with the noisier per-read hooks.

## Agent skills

### Issue tracker

Issues live as GitHub issues, managed via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context layout (`CONTEXT.md` + `docs/adr/` at the repo root). See `docs/agents/domain.md`.
