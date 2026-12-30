# connection-and-auth Specification

## Purpose
定义 `dbx-plugin-jenkins` 的连接配置默认值、端点探测、API Token / Password（CSRF Crumb）/ Session Cookie 认证、同源重定向安全、错误脱敏与嵌套路径编码行为。

## Requirements

### Requirement: 连接配置默认值与凭据托管
系统 MUST 通过 DBX `connection-provider` 收集连接信息，默认使用 `scheme: "https"`、`port: 443`、`context_path: "/"`，在中英文描述中明确提示明文 `http` 仅限可信内网使用，并将 `api_token`、`password` 与 `session_cookie` 严格托管于 DBX Secret Store。

#### Scenario: 隧道运行时端点优先
- **WHEN** DBX lifecycle 传入 `runtime.host` 与 `runtime.port`
- **THEN** Sidecar MUST 优先使用 `runtime.host` 与 `runtime.port` 发起 HTTP/HTTPS 连接，以透明支持 SSH 与代理隧道

#### Scenario: 空协议默认 HTTPS 443
- **WHEN** 调用 `BuildBaseURL` 时 `scheme` 为空字符串且 `port` 未指定
- **THEN** 系统 MUST 默认补齐 `https` 协议与 `443` 端口

#### Scenario: HTTPS 自签名证书选项隔离
- **WHEN** 用户在连接表单选择 `scheme: "http"`
- **THEN** `skip_tls_verify` 配置项 MUST 保持隐藏，且默认值为 `false`

### Requirement: 多模式认证与 CSRF Crumb 管理
系统 MUST 在 Go Sidecar 内按 `api_token` > `password` > `cookie` > `anonymous` 优先级解析认证模式，并在需要时自动维护 CSRF Crumb。

#### Scenario: API Token 认证免 Crumb
- **WHEN** 用户配置 `username` 与 `api_token`
- **THEN** Sidecar MUST 使用 HTTP Basic Auth 发起请求，并跳过 `/crumbIssuer/api/json` 调用

#### Scenario: 账号密码或 Cookie 自动获取并刷新 Crumb
- **WHEN** 用户采用 `password` 或 `session_cookie` 模式且服务端开启 CSRF 保护
- **THEN** Sidecar MUST 自动获取 `/crumbIssuer/api/json` 并在 POST 请求中携带对应 Crumb 请求头；若收到含 `crumb` 的 `403` 响应，MUST 在互斥锁保护下刷新 Crumb 并自动重试一次

### Requirement: 同源重定向校验与先脱敏再截断
系统 MUST 强制限制 HTTP 重定向仅允许同源且最多 10 跳，并在所有错误与日志输出中先脱敏再截断。

#### Scenario: 跨源重定向被阻断且不泄露敏感头
- **WHEN** 服务端返回跨源 `3xx` 重定向响应
- **THEN** 客户端 `CheckRedirect` MUST 立即剥离 `Authorization`、`Cookie`、`Token`、`Jenkins-Crumb` 及动态 Crumb 请求头并拒绝跟随跳转

#### Scenario: 认证与网络错误脱敏截断
- **WHEN** 错误正文包含 API Token、密码、Base64 Basic Auth、Cookie 或 Crumb 值
- **THEN** 系统 MUST 通过 `RedactAndTruncate` 结合 `AllSecrets()` 先执行敏感值替换，再按长度上限截断

### Requirement: 嵌套 Job 路径安全编码
系统 MUST 通过 `EncodeJobPath` 将 Folder / Multibranch 嵌套路径编码为 `/job/{seg1}/job/{seg2}` 格式，并阻断路径穿越与控制字符。

#### Scenario: 非法路径被拒绝
- **WHEN** 输入包含 `..`、`.` 或 ASCII 控制字符的 Job 名称
- **THEN** 系统 MUST 返回 `ErrInvalidParams` 并拒绝发起上游请求

### Requirement: 端点自动探测
系统 MUST 在 `connection/action` 中提供 `detect-endpoint` 动作，用于自动识别 `/` 与 `/jenkins` 路径上的 Jenkins 实例。

#### Scenario: 通过 X-Jenkins 响应头或 API 识别
- **WHEN** 用户触发 `detect-endpoint`
- **THEN** Sidecar MUST 在强制同源 `CheckRedirect` 约束下探测配置路径、`/` 与 `/jenkins`，识别 `X-Jenkins` 响应头或 `/api/json` 并返回可回填表单的 `scheme` 与 `context_path`
