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
