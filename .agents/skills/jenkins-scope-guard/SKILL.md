---
name: jenkins-scope-guard
description: Enforce dbx-plugin-jenkins scope boundaries, Jenkins API query bounds, and Release Manager orchestration compatibility.
---

# Jenkins Scope Guard

1. Check the active change's `01-requirements-summary.md` and `08-tasks.md`.
2. Ensure changes stay within the Jenkins plugin scope (no unrelated refactors or future Sprint creep).
3. Verify all Jenkins list/build queries stay bounded with `tree=` and `{0,limit}`, recursive folder depth is clamped, and `progressiveText` reads stay capped.
4. Preserve backward compatibility for the 4 Release Manager orchestration primitives (`get_release_readiness`, `check_node_health`, `trigger_build_and_wait`, `batch_trigger_builds`).
