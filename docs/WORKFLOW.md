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
- **Reviewer subagent**: see "Reviewer subagent" below.
- **Status (2026-12-03): the lane sessions are retired.** Phase 1 is complete and Phase 2+ isn't split
  into lanes. The lane rules below record how Phase 1 ran; for new work, one session can touch any
  package, still following CLAUDE.md (protocol additive, sim deterministic, done checks, PR to main).

## Where things live
| What | Where |
|---|---|
| Rules (do not edit without Ihsan) | `CLAUDE.md` |
| Design as built | `docs/ARCHITECTURE.md` |
| Task status + follow-ups, handoff summary at the top | `docs/TASKS.md` (Phase 1 mirrors GitHub issues `#1`–`#10`, label `phase-1`; Phase 2+ has no issues yet) |
| Per-task honest log (honors record) | `docs/DEVLOG.md` |
| Process (this file) | `docs/WORKFLOW.md` |
| Session transcripts | `Chats/` |
| Screenshots for PRs | `docs/screenshots/` |
| PR review checklist (reviewer subagent) | `docs/reviewer.md` |
| PM mode: starting prompt, coder/reviewer briefs, refresh script | `docs/auto-manager.md`, `docs/pm/`, `scripts/pm/refresh.sh` |
| Guessed balance numbers waiting on Ihsan | `ASKS.md` |

## Lane ownership (who edits what) — Phase 1, now historical
Use this as a map of who built what. The still-binding parts are the additive-only rule for
shared types and the hotkey rule.
- **Shared, additive-only:** `internal/protocol` (call it out at the top of the PR), and the `Unit`,
  `Order` and `Def` structs. You may **add** fields, but never rename or remove them.
- **`Step()` phases, one file per lane** (`internal/sim`):
  - `unit.go` (`applyCommands`): shared
  - `movement.go`: Lane A
  - `economy.go`, `build.go`: Lane B
- **Packages:**
  - Lane A: `internal/sim/nav`
  - Lane B: `internal/sim/econ`, `internal/sim/defs`, and (Phase 2) `internal/ai`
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
go test -race ./internal/sim/... ./internal/geo/... ./internal/ai/...
go run ./cmd/simbench -ticks 3000          # run twice: the state hash must match
go run ./cmd/simbench -ai 1,2 -ticks 6000  # AI vs AI end to end; run twice, hashes must match
```
**Cross-build determinism** (after touching sim float math; `TestNoFusableFloatMath` already catches
the usual cause). Build three binaries and compare the state line; all three must match. In a worktree
session put this in a script file and run it with `sh`:
```sh
D=$(mktemp -d)
go build -o $D/sb ./cmd/simbench && go build -race -o $D/sb-race ./cmd/simbench && GOARCH=amd64 go build -o $D/sb-amd64 ./cmd/simbench
for b in sb sb-race sb-amd64; do $D/$b -ai 1,2 -ticks 6000 | grep state; done   # amd64 runs under Rosetta
```
Also available: `go run ./cmd/simbench -scenario build` (scripted opening with an economy timeline).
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
  If blocked, don't work around it: give Ihsan the command (e.g. `! gh pr merge N --merge`). Example from
  Lane B: blocked after "handle PR #13 if possible", allowed after "handle your PR requests as you see fit".
- `rm -rf` in a command gets it denied; use `git worktree`/`git branch -d` style safe commands.
- **Worktree-isolated sessions** (lane agents, `isolation: worktree` subagents) refuse any command that
  might reach outside their own worktree. Observed refusals: compound commands that mix `sed -i`, heredoc
  appends and other steps; a command containing the word `hash` (from `grep "state hash"`); and
  `git -C <other worktree> status`. Split work into plain single commands, use the Edit tool for file
  edits, and read simbench output with `tail -1`. When one call in a parallel batch is refused, the others
  still run, so check that an edit landed (a `(cached)` test result is the giveaway) before trusting
  results. Multi-step edits run as a script file in the session scratchpad (`python3 -I script.py args`)
  are accepted where the same code as a heredoc is refused. Reading files elsewhere with the Read tool works.

## Reviewer subagent (from 2026-12-02)
Ihsan's instruction: every PR is reviewed by a **subagent on Haiku**, which may merge it to main and pull
main unless a major issue, real conflict or important decision comes up. Then it stops and reports.
- Brief: the checklist and output format in `docs/reviewer.md` (verdict line, then BLOCKER/SHOULD/NIT),
  plus the merge procedure above. `reviewer.md`'s frontmatter says `model: sonnet` and read-only; Ihsan's
  instruction (Haiku, may merge) overrides it. The reviewer may only resolve append-only MD conflicts. It
  never fixes code.
- Ihsan's standing permission (2026-12-03): review, merge to main and fetch main, **unless** there's a
  major issue, a conflict that isn't append-only, or a decision for Ihsan. It doesn't fix code and doesn't
  close PRs (e.g. a superseded PR goes back to Ihsan).
- Spawn it as a general-purpose agent with `model: haiku` and `isolation: worktree`. It doesn't watch for
  new PRs: either start one per batch, or resume the same agent with SendMessage (it keeps its brief).
  To make it a named agent type for every session, copy `reviewer.md` to `.claude/agents/` and change
  its frontmatter.
- Track record (first runs, from the Lane B session): merged #22, #24 and #26. It correctly stopped #19
  (worktree check, below) and #25 (a same-line TASKS.md conflict; #25 duplicated #26). Its reports can
  lag: once it called #19 unmerged after Ihsan had merged it, so check `main` before acting on a report.
- **Known stop:** merge step 5 (check the lane's worktree is clean) is refused inside an isolated
  worktree. The reviewer correctly stops; Ihsan runs
  `! git -C .claude/worktrees/lane-x status --porcelain` and says whether it's clean. Don't have another
  agent run the check on the reviewer's behalf: that just routes around the same refusal.
- After a run, its worktree (`.claude/worktrees/agent-*`) may hold an obsolete local merge. Remove it
  from the main checkout with `git worktree remove <path> --force` once the PR is on main.
- Brief it with the PR number, branch, what's in scope, and anything unusual that's intended (e.g. a
  cherry-picked commit shared with another PR), so it doesn't flag that as a problem.
- SHOULD/NIT findings don't block a merge; the author follows up in a later PR (e.g. #23 fixed #19's
  `CmdCancelQueue` `Append`).
- Check its report against GitHub before relaying it. Its findings have been accurate, but status can be stale (the #19 case above). It also
  stopped correctly on a same-line TASKS conflict between two docs PRs that agreed (#25 vs #26).

## PM mode (from 2026-12-03)

A PM session manages the work instead of lane sessions: it spawns one coding subagent per task
(worktree, branch, PR), a fresh small reviewer per PR, and keeps docs-only conflicts out of the
way with `scripts/pm/refresh.sh`. Briefs are in `docs/pm/`; the starting prompt is
`docs/auto-manager.md`. What worked:
- One task per agent, at most 2–3 in parallel, chosen so their files don't overlap.
- Fresh reviewers (Haiku) per PR instead of one long-lived reviewer (resumes re-send the whole
  context).
- Merging with `--match-head-commit` so a push after the review is never merged unseen.
- 👁 PRs carry screenshots the agent has opened itself; several "done" PRs had screenshots that
  didn't show the feature (noon instead of dusk, invisible icons), caught only by looking.
- `cmd/game/main.go` and `docs/DEVLOG.md` are the conflict hotspots; demo flags go in their own
  `cmd/game/demo*.go` files.

## Lanes after Phase 1
Phase 1 is complete (#1–#10 closed) and the per-lane agents are retired (2026-12-03). The ownership
table above still describes who wrote what. Movement (`movement.go`, `avoidance.go`, `internal/sim/nav`)
is documented in ARCHITECTURE.md. Its open follow-ups are in TASKS.md under Lane A. The client (`internal/client`: rendering, selection, orders, build menu, HUD) is documented in
ARCHITECTURE.md's Client section. Its open follow-ups are in TASKS.md under Lane C, and its session log is
`Chats/2026-12-02-lane-c-client-phase1.md`.
Economy, construction, defs and the AI (`economy.go`, `build.go`, `internal/sim/econ`, `internal/sim/defs`,
`internal/ai`) are documented in ARCHITECTURE.md. Their open follow-ups are in TASKS.md under Lane B and Phase 2,
and the session log is `Chats/2026-12-02-lane-b-economy-construction-ai.md`.

## Lessons from Lane C (Phase 1)
- **Dependent PRs without stacking:** when PR B needs a change from an unmerged PR A, cherry-pick A's
  commit into B (byte-identical). Git sees identical changes, so A and B merge in either order (#19 and #22).
  Say so in both PR bodies so the reviewer expects the overlap.
- **Contract gaps:** when a lane needs data the protocol doesn't carry, add the field (additive, called out)
  and raise who fills it on the sim side as a decision with options, rather than editing another lane's
  package. Ihsan chose "Lane C fills it in a small follow-up PR" for #10.
- **Mirror rules against the real code:** a client-side copy of sim rules (placement) should be checked
  against the sim once it lands. A throwaway test that imports both, deleted afterwards because the client
  must not import the sim, found two differences. Better still, move the rules into a package both
  import (T12 did this for placement: `internal/placement`).
- **Parallel docs PRs collide:** two lanes ticking the same TASKS line conflict even when they agree.
  Close the redundant PR rather than merging an empty diff (#25 closed in favor of #26).
- **`Closes #N` only when fully done**, otherwise `Part of #N`, and tick TASKS in the PR that finishes it.
- **Screenshots:** `-screenshot` ignores the keyboard, because stray keypresses while the capture window had
  focus once turned on attack-move. Use `-demo-place/-demo-target` to show UI states without a mouse.
- **Worktree-isolated sessions** can't `git pull` the main checkout; Ihsan pulls it. See the
  worktree-isolated sessions gotcha above for the commands that get refused.
- **DEVLOG dates:** use local time. Merge timestamps from GitHub are UTC and can be a day ahead.

## Gotchas found so far
- **cgo:** pass raylib a standalone `rl.Mesh`, never `&someStruct.mesh` (see ARCHITECTURE.md, Client).
- **Determinism:** never iterate a map where order matters, keep slices sorted by ID, and add new state to `Hash()`.
- **`protocol.UnitState` holds a slice (`Queue`)**, so it's no longer comparable: use `reflect.DeepEqual`, not `==` or `slices.Equal`.
- **raylib Esc:** the client calls `SetExitKey(KeyNull)` and quits itself, so Esc can cancel menus first.
- **Float rounding in the sim (T11):** write `float64(a*b) + c`, never `a*b + c`, and use `mathx.Sin/Cos/Acos/Atan2`,
  not `math.*`. Otherwise arm64 fuses the product into FMA and normal, `-race` and amd64 builds disagree.
  `TestNoFusableFloatMath` names the line to fix (ARCHITECTURE.md, Determinism). `internal/ai` isn't
  covered yet.
- **Parallel sessions checking off TASKS.md** produce same-line conflicts (#25 vs #26). Have one session
  own a bookkeeping pass, or expect to close the duplicate.
- **Tests that pass on the first run:** add an assertion proving the test can fail (e.g. the order was
  accepted, the scenario produced units) before trusting it. #7 caught two such tests this way.
- **Placement rules live in one place:** `internal/placement` (T12). The sim (`build.go`
  `placement()`), the client ghost (`hud.go` `placeEnv.place`) and the AI (`canPlace`) all call
  `placement.Check`; change the rules there. Client-only UX (snapping to a metal spot or onto an
  unfinished structure) stays in the client. `TestSimPlacementIsSharedCheck` pins the sim to Check fed
  only snapshot data. The package is in `fmaDirs`, so its float products must be rounded too.
- **Moving float code can change results:** before #45, moving `pos.Norm()` from `sim/build.go` into
  another package changed the last bit of some build sites (Go fused `Dot` into FMAs differently in the
  new function) and 4 of 40 sweep games. With #45's rounding rule that no longer happens, but a refactor
  that claims "no behavior change" should still prove it with the simbench states and a sweep diff.
