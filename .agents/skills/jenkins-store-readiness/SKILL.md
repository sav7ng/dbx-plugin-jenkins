---
name: jenkins-store-readiness
description: Verify dbx-plugin-jenkins DBX Store submission readiness, metadata consistency, package cleanliness, and Apache-2.0 compliance.
---

# Jenkins Store Readiness

1. Verify version alignment across `manifest.json`, `backend/main.go`, `ui-src/package.json`, `ui-src/vite.config.ts`, and `.dbx-store.json`.
2. Verify `LICENSE` is Apache-2.0 and `assets/plugin.svg` + `assets/connection.svg` exist.
3. Run `node scripts/package-target.mjs` and inspect `.dbxp` contents to confirm `openspec/`, `.agents/`, `ui-src/`, `.git/`, and `.dbx-dev/` are excluded.
4. Confirm `.github/workflows/ci.yml` and `.github/workflows/plugin-release.yml` cover Go race tests, UI XSS tests, and 5-platform release builds.
