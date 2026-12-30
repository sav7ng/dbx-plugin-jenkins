# 协议与安全影响评估

> 至少必须做：评估 Manifest 最小权限、默认 `https:443`、Secret Store、`RedactAndTruncate`、同源 `CheckRedirect`、MCP 权限分级、CSP/沙箱与 `SafeHtml` XSS 防护。  
> 禁止做：不得输出真实密码、API Token、Cookie、Crumb 或真实 IP/内网地址。

## 1. 影响结论

## 2. Manifest 最小权限与默认协议

- 权限清单（默认仅 `host.workbench`、`host.events`、`host.storage`、`host.ai`、`host.openUrl:https://github.com`）：
- 默认 `scheme: "https"`、`port: 443` 及内网明文 `http` 警示：

## 3. 凭据隔离、同源重定向与日志脱敏

- Secret Store 托管字段（`api_token`、`password`、`session_cookie`）：
- `stdout` / `stderr` 纪律（`stdout` 仅 JSON-RPC 2.0）：
- 先脱敏再截断（`RedactAndTruncate` + 运行时 `AllSecrets()` 含 Basic Auth Base64、Cookie、Crumb）：
- 同源 `CheckRedirect`（最多 10 跳，跨源剥离 `Authorization`/`Cookie`/`Token`/`Jenkins-Crumb` 及动态 `crumbField` 并拒绝跟随）：
- `EncodeJobPath` 路径穿越防护（拒绝 `..` 与控制字符）：

## 4. MCP 工具权限分级

| 权限级别 | 工具集合 | 注解（`readOnlyHint`/`destructiveHint`） | 风险说明 |
|----------|----------|-------------------------------------------|----------|
| `read` |  | `readOnlyHint: true` |  |
| `write` |  |  |  |
| `full` |  | `destructiveHint: true` |  |

## 5. 沙箱、CSP 与 `SafeHtml` XSS 防护

- `dompurify` 3.5.2 + `DOMParser` 二次白名单与 `new URL()` 协议校验：
- 外链通过 `resolveExternalHref` + `host.openUrl` 打开与非白名单降级策略：

## 6. 自检清单

- [ ] 仅申请最小必需权限
- [ ] 默认 `https:443` 且明确提示内网 `http` 风险
- [ ] 无真实凭据/真实 IP 硬编码
- [ ] 错误与日志严格先 `Redact` 再 `truncate`
- [ ] 跨源重定向已阻断并剥离敏感头
- [ ] MCP 工具注解与 `manifest.json` `access` 严格一致，无 `connectionId`/`password`/`api_token`/`session_cookie` 字段
- [ ] `SafeHtml` XSS 回归测试覆盖富文本/HTML 渲染路径
