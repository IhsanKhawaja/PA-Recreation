# Coder brief (PM mode)

The PM session points every coding subagent at this file. Read all of it before you start.

Repo: Orbitfall, a Go RTS. You run in your own git worktree.

## Before starting
- Read CLAUDE.md, docs/WORKFLOW.md (done checks, merge procedure, worktree gotchas),
  docs/ARCHITECTURE.md, and your item in docs/FEEDBACK.md or docs/TASKS.md. The desired
  behavior and acceptance criteria there are binding.
- Balance comes from docs/PA_UNITS.md: PA values 1:1 (section 10 is our record). If you have
  to guess a number, add a row to ASKS.md.
- Never edit CLAUDE.md. If a rule should change, put a "Suggested CLAUDE.md change" section
  in the PR body.
- Add no new dependencies.

## Branch and protocol
- Branch from origin/main with the name in your brief:
  `git fetch origin && git checkout -b <branch> origin/main`.
- Protocol changes must be additive. Call them out at the top of the PR and put 🔒 in the title.

## Sim determinism
- No map iteration that affects order. Seeded RNG only (derive per-feature values from a hash of
  the seed instead of drawing from the shared world RNG, so other random draws don't shift).
- New state goes into Hash().
- Write every float product as `float64(a*b)` and use mathx trig. TestNoFusableFloatMath enforces it.

## Done checks, all required before the PR
- `gofmt -l cmd internal` is empty.
- `go vet ./...`, `go build ./...` and `go test ./...` pass.
- `go test -race ./internal/sim/... ./internal/geo/... ./internal/ai/...` passes.
- `go run ./cmd/simbench -ticks 3000` twice and `go run ./cmd/simbench -ai 1,2 -ticks 6000`
  twice give matching hashes.
- If you change sim, AI or balance: `go run ./cmd/simbench -seeds 1-40 -ticks 40000 | tail -15`
  on main and on your branch, and report both. 0 unfinished and no NaN/panic are required. If
  games stop finishing, tune the AI, not the PA stats.
- Client-only changes skip the sweep but still run the full `go test ./...`.

## Tests
Write the test that defines done first where possible. Client logic that can be tested without
raylib (pure functions) gets tests.

## Visual items (👁)
- Capture before and after images with `-screenshot` and the `-demo-*` flags (see README and
  cmd/game). Add a demo flag if needed, in its own `cmd/game/demo*.go` file (main.go is a
  merge-conflict hotspot).
- Save them in docs/screenshots/ and link them in the PR body with absolute GitHub blob URLs:
  `https://github.com/IhsanKhawaja/PA-Recreation/blob/<branch>/docs/screenshots/<file>.png?raw=1`
- **Look at every screenshot yourself with the Read tool** and confirm it actually shows the
  feature (right zoom, right sun angle, feature visible). Say in the PR what each image shows.
- Measure frame time uncapped (vsync off) with 500 fake units, before and after, for anything
  drawn per unit or per frame.
- In the PR, say exactly what to look at in `go run ./cmd/game`.

## Docs, all in the same PR
- A docs/DEVLOG.md entry appended at the end: today's date, the item ID, what worked, what went
  wrong, and steering = "PM-delegated subagent, no human steering".
- Tick your item in docs/TASKS.md and add follow-ups under it.
- An ARCHITECTURE.md note if the structure changed.

## Commits and PR
- Commit subject: `area: what changed`. Every commit message ends with:
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`
- Merge origin/main before opening the PR. For TASKS/DEVLOG conflicts keep both sides, main
  first. Rerun the checks after the merge.
- `gh pr create --base main`, item ID in the title, 🔒/👁 in the title where they apply.
- The PR body lists every gameplay decision you made and ends with:
  `🤖 Generated with [Claude Code](https://claude.com/claude-code)`
- Do NOT merge your own PR.

## Scope and limits
- Stay in the files your brief names. If you must go wider, say so at the top of the PR.
- If the item is ambiguous or far bigger than ~2 hours, ship the smallest version that meets
  the acceptance criteria and say what you cut.
- If a command is denied by the permission system, don't work around it. Report it.
- `git reset --hard` is usually denied; use `git merge --ff-only` or a fresh branch instead.

## Final report (your last message, short)
PR number and URL; what changed for the player; decisions made; check results with hashes;
sweep numbers if run; follow-ups; anything unverified.
