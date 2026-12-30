---
name: jenkins-mcp-security-review
description: Audit DBX MCP 24-tool parity, annotations, schema hygiene, Redirect safety, Redact-before-truncate, default HTTPS, path safety, and SafeHtml XSS protections.
---

# Jenkins MCP Security Review

1. Read `.agents/rules/jenkins-mcp-security.mdc`, `manifest.json`, `backend/internal/jenkins/`, `backend/internal/mcp/`, and `ui-src/src/utils/sanitizeHtml.ts`.
2. Verify 1-to-1 parity across all 6 toolsets and 24 tools between `manifest.json` and `mcp/tools` (`TestManifestMCPParityAndSchema`).
3. Verify `readOnlyHint: true` is ONLY on `read` tools and `destructiveHint: true` ONLY on `full` tools (`delete_job`, `delete_build`).
4. Confirm no tool schema accepts `connectionId`, `password`, `api_token`, or `session_cookie`.
5. Confirm default connection config uses `scheme: "https"` and `port: 443` with explicit LAN-only HTTP warnings in EN and `zh-CN`.
6. Confirm same-origin `CheckRedirect` strips `Authorization`/`Cookie`/`Token`/`Jenkins-Crumb`/dynamic crumb header and `RedactAndTruncate` redacts runtime `AllSecrets()` before truncation.
7. Confirm `EncodeJobPath` blocks traversal and `sanitizeHtml.test.ts` passes full XSS regression coverage.
