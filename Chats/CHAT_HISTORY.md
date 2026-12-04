# Planning Chat History — Orbitfall (PA-Recreation)

A record of the planning conversation between Ihsan and Claude (claude.ai chat) that set up
the honors project: a Planetary Annihilation–style RTS in Go, built with Claude Code.
Ihsan's messages are quoted or closely summarized. Claude's replies are summarized.

**Dates:** 2026-12-02 → 2026-12-03 (America/Chicago)
**Repo:** `github.com/IhsanKhawaja/PA-Recreation` (game codename "Orbitfall")

---

## Summary

### Key decisions
| Area | Decision |
|---|---|
| Project | Recreate Planetary Annihilation in Go using agentic AI (Claude Code + GitHub) |
| Constraint | Go only. Professor's prompt: "Dream big". |
| Time budget | ~2 days / 36 working hours, solo, Claude Max plan, no formal deliverables |
| Engine | **raylib-go** (cgo, OpenGL 3.3, works on Apple Silicon). Kaiju considered but rejected (Mac support WIP). |
| Architecture | Deterministic headless sim (`internal/sim`) ↔ plain-data contract (`internal/protocol`) ↔ raylib client (`internal/client`). Multi-body world (`Body`/`BodyID`) for future planet smashing. 20 Hz fixed tick. |
| Dev machine | M5 Pro MacBook as primary. Windows desktop for weekend testing later. |
| IDE | GoLand (switched from VS Code) |
| Scope | Land/air/sea/bot factories, unit control, basic or no multiplayer, design for (not build) planet smashing, orbital/interplanetary as a stretch goal |
| Agent workflow | Phase 0 with a single agent → parallel worktree lanes → reviewer subagent → PRs → CI + GitHub auto-merge for routine PRs, human handles the exceptions |
| Lane syncing | Lanes sync only from `main` (hub and spoke), never from each other |
| Models | Opus default; Sonnet for routine lanes; Haiku for cheap subagents; Fable only when stuck (may use usage credits) |
| Terrain look | Flat hex tiles (no color blending) |
| Resource UI | Net rate on the bar, breakdown on hover |
| Unit names | Our own display names + stable internal def IDs |
| Commander | Main gun + Uber Cannon only, for now |
| Titans | Out of scope |

### Files produced in this chat
| File | Purpose |
|---|---|
| `CLAUDE.md` | Project rules: scope, architecture, determinism, workflow |
| `.claude/settings.json` | Permission allow/deny rules for Claude Code |
| `.gitignore`, `.gitattributes` | Repo hygiene and line endings |
| `docs/TASKS.md` | The phase plan (Phases 0–4) as checkboxes |
| `docs/DEVLOG.md` | Dev log template for the honors write-up |
| `.claude/agents/reviewer.md` | Read-only reviewer subagent (checks diffs against CLAUDE.md) |
| `.github/workflows/ci.yml` | CI: gofmt, vet, build, test, race (sim) |
| `docs/FEEDBACK.md` (+ screenshots) | Playtest feedback round 1: items V1–V6, U1–U4, G1–G9 |
| `docs/reference/PA_UNITS.md` | PA TITANS unit reference, first roster, tasks R1–R6 |

---

## Conversation log

### 1. Project kickoff — Dec 2, 12:09
**Ihsan:** Needs an honors project ("make something with agentic AI"). Had earlier wanted a
Wizard of Legend × Noita 3D game, but is switching to *recreating an existing game*,
Planetary Annihilation, to practice agentic development with Claude Code + GitHub. Only
constraint: Go. Professor: *"Dream big — what's something you wouldn't be able to develop on
your own, but could if you had a tireless Go programmer working for you?"* Asked: what apps
and tools are needed, Mac or Windows, can both be used, how to split tasks, whether to use
multiple agents, and whether Claude needs to know how PA works.

**Claude:**
- Go has no full engine. Recommended **raylib-go** over Kaiju (Vulkan, Mac WIP) and g3n/go-gl.
- Proposed copying PA's server/client split: a deterministic headless sim, networking, and a
  rendering client. A headless sim lets agents check their own work with `go test`.
- Install list: Go, Git, `gh`, Claude Code, an editor, a C compiler (cgo), Blender (optional).
- Mac as primary, Windows for testing. `.gitattributes` and GitHub Actions for cross-platform safety.
- Multi-agent in phases: single agent for the foundation, then parallel worktrees, subagents
  for review/tests. Agent teams later.
- Asked about deadline, solo vs team, Claude plan, MVP scope, and deliverables.

### 2. Scope and constraints — Dec 2, 12:24
**Ihsan:** 2 days / 36 hours. Wants to stick with something familiar. Scope: land/air/sea/bot
fabrication, unit control, basic or no multiplayer, no planet smashing (but design for it),
maybe orbital/interplanetary. Solo, Max plan, no deliverables. Confident from a hackathon
where his team built a semi-ambitious project in 7 hours.

**Claude:** Called 36 hours realistic for a vertical slice, and flagged sphere movement and
3D picking as the time sinks. Gave a feasibility table (core vs stretch vs skip), multi-body
design rules (`Body`, units store `BodyID` + local position), Mac-only sprint setup with
primitive art, and an hour-by-hour plan (Phase 0: hours 0–4 single agent; Phase 1: hours 4–20,
3 parallel lanes; combat/AI; stretch; wrap-up). Key tip: queue test-defined tasks overnight.

### 3. CLAUDE.md + setup — Dec 2, 14:13
**Ihsan:** Asked for a draft CLAUDE.md, a list of tools to install, and any setup needed
before prompting.

**Claude:** Delivered `CLAUDE.md` and a starter zip (`.claude/settings.json`, `.gitignore`,
`.gitattributes`, `docs/TASKS.md`, `docs/DEVLOG.md`). Gave install commands, folder setup
(avoid iCloud-synced folders), the Phase 0 kickoff prompt (plan mode, review the types first),
and sprint tips (`claude -w` lanes, `/clear` between tasks).

### 4. Switching to GoLand — Dec 2, 14:20
**Ihsan:** "I plan on using GoLand, any changes needed?"

**Claude:** No file changes needed. GoLand student license, optional Claude Code plugin,
**exclude `.claude/worktrees`** from indexing, gofmt on save, a run configuration for
`./cmd/game`, and run lanes in an external terminal.

### 5. Consolidated install list — Dec 2, 14:46
**Ihsan:** Asked for a new full list, assuming most files would be installed in the project folder.

**Claude:** Corrected the assumption: tools install system-wide, and Go libraries go to the
module cache (`~/go/pkg/mod`), tracked by `go.mod`/`go.sum`. Gave a step-by-step list (Xcode
CLT, Homebrew, `brew install go git gh tmux`, Claude Code, GoLand, sign-ins, verification
commands, project creation, GoLand config, starting `claude`).

### 6–7. Where to run commands; desktop app vs CLI — Dec 2, 14:48–14:50
**Ihsan:** Should commands run at the top-level directory? Since the Claude app is installed,
skip the curl install?

**Claude:** Installs can run from anywhere (don't `cd` to `/`). `claude` must start inside the
project folder. Keep the CLI install: the desktop app doesn't provide the `claude` command
used for GoLand's terminal, worktree lanes, and the JetBrains plugin.

### 8. PATH issue — Dec 2, 14:54 (screenshot)
**Ihsan:** `claude: command not found` after installing.

**Claude:** The install worked, but `~/.local/bin` wasn't on PATH. Fix:
`echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc`.

### 9. GitHub auth error — Dec 2, 14:56 (screenshot)
**Ihsan:** `gh auth status` showed an invalid keyring token.

**Claude:** Re-login with `gh auth login -h github.com` (HTTPS, authenticate Git, browser).
Logout first if needed.

### 10–11. Manual project setup check — Dec 2, 15:00–15:07 (screenshot)
**Ihsan:** Created the project in GoLand and the repo with GitHub Desktop, and copied the
files over manually. Verification showed everything fine except a missing `go.mod`.

**Claude:** Gave a verification checklist (hidden dotfiles, module path, remote, stray
GitHub Desktop folder). Then: `go mod init github.com/IhsanKhawaja/PA-Recreation`, commit, push.

### 12. "Shared project settings" not found — Dec 2, 15:34
**Claude:** It may be labeled differently. Test with `run git status` (allow-listed, so no
prompt if loaded), check `pwd`/trust, and `claude doctor`. Not a blocker.

### 13–15. "Credit balance too low" — Dec 2, 15:40–15:46 (screenshot)
**Ihsan:** Got credit errors despite having Max.

**Claude:** `/status` showed **"API key: /login managed key"** and a Console organization:
logged in via the Anthropic Console (API credits), not the Max subscription. Fix: `/logout`
→ `/login` → "Claude account with subscription". Also confirmed **Shared project settings
were loaded**. Gave verification steps. Ihsan resolved it.

### 16. Phase 0 complete — Dec 2, 16:10 (screenshot of the planet)
**Ihsan:** Shared Claude Code's Phase 0 report: all 8 tasks committed, checks green, hex-like
icosphere planet with terrain, sea, 24 metal spots, orbit camera, a simbench determinism hash,
and flagged items (WASD vs A/S hotkey conflict, missing cell lookup). Asked: (1) how to move to
multiple agents without falling into "change x y z" chat micromanagement, (2) where the rest of
the plan lives, (3) how to keep context from degrading.

**Claude:**
1. **Feedback goes into files, not chat.** One-off fixes go to a lane or PR comment; rules go
   in CLAUDE.md. Before splitting: settle hotkeys (arrows + middle-drag orbit, letters for
   commands), build the shared cell lookup on `main`, push, and create GitHub issues. Run
   lanes with `claude -w lane-a/b/c` and merge often.
2. The plan lives in **`docs/TASKS.md`**. CLAUDE.md holds the rules, not the schedule.
3. One task per session plus `/clear`, handoff notes in TASKS/DEVLOG, `/compact` with
   instructions, a lean CLAUDE.md, and periodic doc syncs.

### 17. Who edits the .md files; when to switch models — Dec 2, 18:01
**Claude:** CLAUDE.md is human-owned (agents propose changes in PR descriptions). TASKS.md
and ARCHITECTURE.md are agent-maintained. DEVLOG holds agent facts plus Ihsan's reflections.
Use GitHub issues and per-lane devlogs to avoid merge conflicts. Models (per the Claude Code
docs): Opus default, Sonnet for routine lanes, Haiku for subagents, **Fable only when stuck**
(may bill usage credits). `/model` + "s" switches for one session. Use `/effort` and `ultrathink`.

### 18. Reviewer subagent — Dec 2, 20:28
**Claude:** Delivered `.claude/agents/reviewer.md`: a read-only Sonnet subagent that checks
the branch diff against CLAUDE.md (architecture, determinism, scope, tests, logic bugs) and
outputs `VERDICT: READY / CHANGES NEEDED` with BLOCKER/SHOULD/NIT findings. Suggested a
CLAUDE.md rule to run it before every `gh pr create`.

### 19. Reviewer vs human merging — Dec 2, 20:30
**Claude:** The reviewer comes *before* the human, not instead of them. Human review effort
scales with the verdict. The human stays the merge gate and playtests for feel.

### 20. Going hands-off / overnight work — Dec 2, 20:31
**Claude:** Stop line-by-line review but keep the merge decision (`gh pr merge --squash`).
Overnight: launch lanes with `--permission-mode auto`, keep the Mac awake with `caffeinate -dims`
(lid open, plugged in), give each lane a queue of issues with an "unattended mode" prompt
(never merge, skip blocked issues, write a devlog summary), favor test-defined tasks, watch
usage limits. Morning routine: read summaries, playtest, merge, sync lanes.

### 21. Lanes pulling from each other — Dec 2, 20:35
**Claude:** Don't. Hub and spoke: sync only from `main`. Small PRs merged often. Merge
(not rebase) `main` into lanes. Stacked PRs only if unavoidable. Use a throwaway local
`playtest` branch to preview the combined lanes.

### 22. Autonomous merging to main — Dec 2, 20:37
**Ihsan:** With hundreds of small PRs, lanes will stall waiting on each other. Should the
reviewer be allowed to merge?

**Claude:** Agreed the human gate becomes a bottleneck. Proposed **enforced** automation:
the reviewer stays read-only, and lanes run `gh pr merge --auto --squash`, so GitHub merges only
when CI passes. Delivered `.github/workflows/ci.yml` (Ubuntu, raylib deps, gofmt/vet/build/
test/race). GitHub setup: allow auto-merge, protect `main` (required check, up-to-date branches;
the Student Pack gives Pro). A CLAUDE.md merge policy lists the exceptions that need human
review (protocol changes, out-of-lane files, leftover findings, visual changes). Reduce
conflicts by splitting the hotspots (defs per file, self-registering systems). Safety net: tag
playable builds, revert squash commits.

### 23. Playtest feedback round 1 — Dec 3, 17:02 (3 screenshots)
**Ihsan:** Gave detailed feedback across Visual (selection ring clipping into terrain, order
lines/waypoints, build holograms, build beams, distinct multi-part models, blurry terrain),
UI (Esc pause menu + settings, auto-open build menu, merged net resource rates, icon-based
selection panel), and Gameplay (box-select units vs structures, double-click select all
similar, queue on unfinished factories, higher air units, follow, assist, fog of war,
last-seen ghosts, delete with confirmation).

**Claude:** Asked two questions. Ihsan chose **flat hex tiles** and **net rate + hover
breakdown**. Delivered `docs/FEEDBACK.md` with screenshots: 19 items (V1–V6, U1–U4, G1–G9),
each with problem, desired behavior, acceptance criteria, and notes, plus a decisions table
and a dependency plan: **one protocol batch PR first**, then five parallel lanes, with a
priority order if time runs short.

### 24. PA unit reference — Dec 3, 19:03
**Ihsan:** Asked for an MD file covering each PA/TITANS unit, for re-implementation.

**Claude:** The old PA wiki was unreachable, so Claude researched the PA Lobby unit database
(palobby.com/units). Delivered `docs/reference/PA_UNITS.md`: how PA's numbers work (build
rate = metal/s, energy per metal, target layers, energy-per-shot weapons), tables for the
commander, bots, vehicles, air, naval, orbital, Titans, and structures, a suggested 12-unit
first roster, and 6 open questions.

### 25. Unit decisions — Dec 3, 19:19
**Ihsan:** Own names. Hover/amphibious/subs later. Energy-per-shot as tasks. Wreckage/reclaim
as a lower-priority task. Radar separate from vision: yes. Commander: gun + Uber Cannon only.
Remove Titans.

**Claude:** Updated PA_UNITS.md: Titans removed, proposed original names with stable def IDs
(Rigger, Scrapper, Lobber, Wrench, Bulwark, Skyhook, Hoverwright, Kite, Anvil, Shipwright,
Cutlass, Sentinel), a decisions table, tasks **R1** naming, **R2** first roster, **R3** commander
loadout, **R4** energy-per-shot, **R5** radar, **R6** wreckage/reclaim (low), plus a backlog.

### 26. Chat history — Dec 3, 22:51
**Ihsan:** Asked for an MD file of the chat history. → This file.
