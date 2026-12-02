# Dev Log

Agent-driven development log. One entry per task.

<!-- Template:
## YYYY-MM-DD HH:MM — <task name>
- **Session/branch:**
- **What was built:**
- **What worked:**
- **What went wrong:**
- **How I steered / corrected the agent:**
-->

## 2026-12-02 16:00 — Phase 0 planning
- **Session/branch:** main (Phase 0 commits go directly to main, per Ihsan)
- **What was built:** Design proposal: package layout, first draft of protocol Command/Snapshot/TerrainData, World/Body structs.
- **What worked:** Ihsan approved the plan unchanged.
- **What went wrong:** My first attempt to present the design was interrupted partway through; the session moved to plan mode and the design became a written plan file.
- **How I steered / corrected the agent:** Asked to see the contract and core structs before any code was written.

## 2026-12-02 16:10 — Repo skeleton + raylib window
- **Session/branch:** main
- **What was built:** Directory layout, raylib-go v0.63.0 dependency, `cmd/game` opens a 1280x800 window with an FPS counter, `cmd/simbench` stub, `internal/sim/defs` placeholder.
- **What worked:** raylib-go builds with cgo on macOS (Cocoa backend); the window initializes cleanly.
- **What went wrong:** Nothing blocking. raylib's bundled stb_vorbis prints a harmless C compiler warning on every cold build.
- **How I steered / corrected the agent:** —

## 2026-12-02 16:20 — internal/protocol first draft
- **Session/branch:** main
- **What was built:** IDs (Player/Entity/Body/Def), Layer enum, flat `Command` with CommandKind, `Snapshot` (bodies, units, players), `Resource`, and a once-per-body `TerrainData`. Gob round-trip tests prove the contract stays plain data.
- **What worked:** The approved draft went in unchanged.
- **What went wrong:** Protocol needs `mathx.Vec3`, but mathx was scheduled as the next task, so this commit adds just the `Vec3` type; the operations come in the mathx task.
- **How I steered / corrected the agent:** —

## 2026-12-02 16:30 — internal/sim/mathx
- **Session/branch:** main
- **What was built:** float64 `Vec3` with Add/Sub/Scale/Neg/Dot/Cross/Len/Dist/Norm/Lerp/Slerp/ProjectOnPlane/AngleTo/AnyPerp/ApproxEq, plus table tests.
- **What worked:** Tests passed on the first run. Slerp handles the parallel and antipodal edge cases (antipodal matters for great-circle paths to the far side of the planet).
- **What went wrong:** —
- **How I steered / corrected the agent:** —
