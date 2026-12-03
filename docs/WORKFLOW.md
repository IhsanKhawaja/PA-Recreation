# Orbitfall Workflow (how work gets in)

How parallel agents, PRs and merges work on this project. CLAUDE.md holds the rules; this file
records the process and the lessons learned applying them. Written at the end of the
2026-12-02 integrator session (full transcript: `Chats/2026-12-02-phase0-to-phase1-integration.md`).

## Roles
- **Ihsan**: architect, reviewer, integrator. Decides scope, approves designs, and merges (or
  explicitly asks an agent to merge).
- **Lane agents** (A movement, B economy, C client): separate Claude Code sessions, each in its own
  worktree under `.claude/worktrees/lane-a|b|c`, working on GitHub issues labelled `lane-*`.
- **Integrator session**: a Claude Code session in the main checkout. It does shared/cross-lane work
  (e.g. #1 unit core, `internal/geo`), resolves conflicts, and merges when asked.

## Where things live
| What | Where |
|---|---|
| Rules (do not edit without Ihsan) | `CLAUDE.md` |
| Design as built | `docs/ARCHITECTURE.md` |
| Task status + follow-ups | `docs/TASKS.md` (mirrors GitHub issues `#1`–`#10`, label `phase-1`) |
| Per-task honest log (honors record) | `docs/DEVLOG.md` |
| Process (this file) | `docs/WORKFLOW.md` |
| Session transcripts | `Chats/` |
| Screenshots for PRs | `docs/screenshots/` |

## Lane ownership (who edits what)
- **Shared, additive-only:** `internal/protocol` (call it out at the top of the PR), and the `Unit`,
  `Order` and `Def` structs. You may **add** fields, but never rename or remove them.
- **`Step()` phases, one file per lane** (`internal/sim`):
  - `unit.go` (`applyCommands`): shared
  - `movement.go`: Lane A
  - `economy.go`, `build.go`: Lane B
- **Packages:**
  - Lane A: `internal/sim/nav`
  - Lane B: `internal/sim/econ`, `internal/sim/defs`
  - Lane C: `internal/client`
  - Shared: `internal/geo` (spatial queries used by sim and client)
- **Camera vs hotkeys:** the camera uses arrow keys, middle-drag and the wheel only. All letter keys
  are reserved for structure/unit hotkeys. Context-sensitive keys are planned (e.g. P = fabricator in
  a factory menu, P = patrol with units selected).

## Branches and PRs
1. Start every task from fresh main: `git fetch origin && git checkout -b <lane>/<issue>-<slug> origin/main`.
2. **Open PRs with base `main`. Never stack a PR on another lane branch.** PR #17 was opened with base
   `worktree-lane-c`. "Merging" it after #14 landed put the work only into that branch, and a
   follow-up PR #18 was needed to get it onto main. GitHub's "MERGED" doesn't mean the work reached main.
3. Use `Closes #N` only when the issue is fully done, otherwise `Part of #N`.
4. The PR body includes what changed, the design decisions to review, the tests, the done checks, and how
   to check it visually. Add a DEVLOG entry and tick TASKS.md in the same PR.

## Done checks (before asking for review)
```sh
gofmt -l cmd internal        # in the main checkout use this, not `gofmt -l .`: `.` also
                             # scans the lane worktrees under .claude/worktrees/
go vet ./...
go test ./...
go build ./...
go test -race ./internal/sim/... ./internal/geo/...
go run ./cmd/simbench -ticks 3000   # run twice: the state hash must match
```
For visual work, `go run ./cmd/game -screenshot out.png [-yaw Y -pitch P -seed S]` renders 30 frames,
saves a PNG and exits. simbench prints the `-yaw/-pitch` values that center each commander.

## Merging (integrator procedure)
For each PR, in the order Ihsan gives:
1. `gh pr view N --json baseRefName`. It must be `main`; if not, retarget with `gh pr edit N --base main`.
2. Simulate the merge without touching anything: `git merge-tree --write-tree --name-only origin/main origin/<branch>`.
3. If there are conflicts, merge `origin/main` into a temporary copy of the branch and resolve:
   - **MD files** (CLAUDE.md rule): if the other side only added a task or line, keep both
     (main's entries first in DEVLOG). If a conflict contradicts the line being added, **stop and
     ask Ihsan**. Example handled: #13 left an open question in TASKS.md that #16 answered, so the
     question was dropped and the answer kept.
   - **Code conflicts:** so far only "both added a field at the end of a struct" (keep both). Anything
     semantic: stop and ask.
4. Run the done checks on the merged result, plus a game screenshot if the client changed.
5. Before pushing to a lane branch, check that the lane's worktree is clean (`git -C .claude/worktrees/lane-x status`).
   The lane agent must pull before its next push to that branch.
6. Push the resolution to the PR branch, `gh pr merge N --merge`, then `git pull` on main.
7. After merging, PRs that each appended to DEVLOG will conflict with each other. That's expected; repeat from step 2.

## Claude Code permissions (observed)
- `gh pr merge`, and deleting remote branches, are blocked by the auto-mode safety check unless Ihsan
  **directly** asks in the current message (approving a plan that contains the step was not enough).
  If blocked, don't work around it: give Ihsan the command (e.g. `! gh pr merge N --merge`).
- `rm -rf` in a command gets it denied; use `git worktree`/`git branch -d` style safe commands.

## Gotchas found so far
- **cgo:** pass raylib a standalone `rl.Mesh`, never `&someStruct.mesh` (see ARCHITECTURE.md, Client).
- **Determinism:** never iterate a map where order matters, keep slices sorted by ID, and add new state to `Hash()`.
