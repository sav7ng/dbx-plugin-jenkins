# 实现设计

> 至少必须做：清晰拆分 `manifest.json`、`backend/`（`dbxsdk`/`jenkins`/`service`/`mcp`/`plugin`）和 `ui-src/`。

## 1. 总体架构与数据流

## 2. 后端 Sidecar 设计

- `internal/jenkins/`（认证模式、CSRF Crumb、同源 `CheckRedirect`、`EncodeJobPath`、`PostBuild`、`GetProgressiveText`、`RedactAndTruncate`）：
- `internal/service/`（`tree=` 裁剪、有界递归、`wfapi/describe` 降级、Release Manager 编排原语）：
- `internal/mcp/`（6 Toolsets、24 Tools、便携 Schema、会话池）：
- `internal/plugin/`（lifecycle 隧道覆盖、`detect-endpoint`、JSON-RPC 路由）：

## 3. 前端沙箱工作台设计

- `src/bridge/`、`src/context/`、`src/theme/`：
- `src/utils/sanitizeHtml.ts` 与 `src/components/SafeHtml.tsx`：
- 页面与抽屉组件变更：

## 4. 兼容性与性能策略

- Jenkins 2.x LTS / Weekly 及缺失 Stage View 插件兼容：
- `tree=` 字段裁剪、`{0,limit}` 分页、`progressiveText` 512KB 上限：
