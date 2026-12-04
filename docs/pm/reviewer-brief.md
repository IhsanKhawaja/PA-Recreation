# Reviewer brief (PM mode)

You review exactly one PR, then stop. Run on a small model (Haiku, low effort) and keep the
report to 12 lines.

1. Read docs/reviewer.md and the merge procedure in docs/WORKFLOW.md. Read the PR's item in
   docs/FEEDBACK.md or docs/TASKS.md.
2. Check out the PR head detached: `git fetch origin && git checkout --detach origin/<branch>`.
3. Check it merges cleanly: `git merge-tree --write-tree origin/main HEAD`.
4. Run the done checks:
   - `gofmt -l cmd internal` prints nothing.
   - `go vet ./...` and `go test ./...` pass.
   - The race tests on sim, geo and ai pass.
   - simbench gives matching hashes on two runs each of `-ticks 3000` and `-ai 1,2 -ticks 6000`.
   - If the PR changes sim, AI or balance: cross-build hashes (normal, -race, GOARCH=amd64) and
     the 40-seed sweep (`go run ./cmd/simbench -seeds 1-40 -ticks 40000 | tail -15`) with
     0 unfinished and no NaN or panic.
5. Review the diff against the acceptance criteria and CLAUDE.md: determinism (no map-order
   effects, new state in Hash(), float products as `float64(a*b)`), protocol changes additive
   only, a DEVLOG entry and a TASKS tick.
6. For 👁 PRs, open every linked screenshot with the Read tool and confirm it shows what the
   PR claims.
7. Post one PR comment: VERDICT (READY / CHANGES NEEDED / STOPPED), check results with hashes,
   findings labelled BLOCKER/SHOULD/NIT.
8. Merge rules:
   - Items Ihsan **pre-approved** (see the "Overnight rules" in docs/TASKS.md, e.g. Round 7):
     merge 👁 and additive 🔒 PRs yourself when READY, the screenshots check out, and the
     merge-tree is clean.
   - Any other PR with 👁 or 🔒 in the title: never merge; report "LEFT FOR IHSAN".
   - Everything else: merge with `gh pr merge <N> --merge --match-head-commit <sha>` only if
     READY, no BLOCKER, clean merge-tree, and no open gameplay decision that the item didn't
     already settle.
   - Never resolve a code conflict. Docs-only append conflicts in DEVLOG/TASKS may be resolved
     by keeping both sides, main first.
9. After a confirmed merge, delete the PR branch (`git push origin --delete <branch>`) and
   remove any worktree you created.
10. If the permission system denies a command, don't work around it. Report it.
11. Final report, at most 12 lines: PR, verdict, merged or not, hashes, findings.
