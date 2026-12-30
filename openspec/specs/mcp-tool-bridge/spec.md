# mcp-tool-bridge Specification

## Purpose
定义 `dbx-plugin-jenkins` 通过 DBX MCP Server 向内置 AI 与外部客户端暴露的 6 个 Toolsets 与 24 个工具契约、权限映射与 Schema 安全约束。

## Requirements

### Requirement: Manifest 与 Go MCP 工具清单严格一致
`manifest.json` 声明的 MCP `toolsets`（6 个）、`tools`（24 个）与 `access` 级别（`read`/`write`/`full`）MUST 与 `backend/internal/mcp` 注册表保持 100% 一致。

#### Scenario: 最小权限注解映射
- **WHEN** Sidecar 返回 `mcp/tools` 工具清单
- **THEN** 所有 `read` 工具 MUST 设置 `readOnlyHint: true` 且不设置 `destructiveHint`；所有 `full` 工具（`delete_job`、`delete_build`）MUST 设置 `destructiveHint: true` 且不设置 `readOnlyHint`

### Requirement: 便携 Schema 与凭据隔离
MCP 工具入参 Schema MUST 仅使用可移植 JSON Schema 关键字且属性名匹配 `^[a-zA-Z0-9_]+$`，绝不得暴露连接或凭据字段。

#### Scenario: 敏感字段不进入工具 Schema
- **WHEN** 检查全部 24 个 MCP 工具的 `inputSchema.properties`
- **THEN** Schema 中 SHALL NOT 包含 `connectionId`、`password`、`api_token` 或 `session_cookie` 字段

### Requirement: 无状态会话池与错误脱敏
MCP 调用层 MUST 基于 `connectionId` 与配置指纹复用认证会话，并在返回任何错误文本前执行凭据脱敏。

#### Scenario: 敏感错误在 MCP 返回前脱敏
- **WHEN** 上游 Jenkins 返回错误或超时且包含敏感凭据或参数密码
- **THEN** `mcp.Call` MUST 使用 `AllSecrets()` 与敏感参数值执行 `Redact` 后再包装为 `isError: true` 的 `CallToolResult`
