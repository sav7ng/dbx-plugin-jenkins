---
name: jenkins-ui-review
description: Review React 18 + Ant Design 5 UI changes for DBX sandbox compliance, theme polarity guard, Folder/Console UX, and SafeHtml usage.
---

# Jenkins UI Review

1. Read `.agents/rules/jenkins-react-antd-quality.mdc`.
2. Verify `MemoryRouter`, `base: "./"`, no native `alert`/`confirm`/`prompt`, no external CDNs, no top-bar read-only lock, and no UI "Delete Job" action.
3. Verify `themeTokens` are passed ONLY in `auto` mode and pass luminance polarity checks in `theme.ts`.
4. Verify all external HTML passes through `SafeHtml` and links open via `resolveExternalHref` + `openExternalUrl`.
5. Verify table explicit column widths + `scroll.x` + `ellipsis`, Folder breadcrumb navigation, and live `progressiveText` console controls.
