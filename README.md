<p align="center">
    <a href="https://github.com/sav7ng/dbx-plugin-jenkins" target="_blank" rel="noopener noreferrer">
        <img width="96" src="./assets/plugin.svg" alt="dbx-plugin-jenkins logo" />
    </a>
</p>

<p align="center"><b>dbx-plugin-jenkins</b>，面向 Jenkins Controller（2.x LTS / Weekly）的 DBX 控制台与发版编排 MCP 桥接插件。</p>
<p align="center">
<a href="https://github.com/sav7ng/dbx-plugin-jenkins/releases"><img alt="GitHub release" src="https://img.shields.io/github/release/sav7ng/dbx-plugin-jenkins.svg?style=flat-square&include_prereleases" /></a>
<a href="https://github.com/sav7ng/dbx-plugin-jenkins/commits"><img alt="GitHub last commit" src="https://img.shields.io/github/last-commit/sav7ng/dbx-plugin-jenkins.svg?style=flat-square" /></a>
<a href="https://github.com/sav7ng/dbx-plugin-jenkins/actions"><img alt="GitHub Workflow Status" src="https://img.shields.io/github/actions/workflow/status/sav7ng/dbx-plugin-jenkins/ci.yml?branch=main&style=flat-square" /></a>
<a href="./LICENSE"><img alt="License" src="https://img.shields.io/github/license/sav7ng/dbx-plugin-jenkins.svg?style=flat-square" /></a>
<img alt="Jenkins 2.x LTS" src="https://img.shields.io/badge/Jenkins-2.x%20LTS-e11d48?style=flat-square" />
<img alt="MCP 24 Tools" src="https://img.shields.io/badge/MCP-24%20Tools-0ea5e9?style=flat-square" />
<br />
<a href="https://dbxio.com">DBX 官网</a> ·
<a href="https://github.com/t8y2/dbx-store">DBX 插件商店</a> ·
<a href="#dbx-同系列插件">DBX 同系列插件</a> ·
<a href="https://github.com/sav7ng/dbx-plugin-jenkins/releases">Releases</a> ·
<a href="https://github.com/sav7ng/dbx-plugin-jenkins/issues">提交反馈</a>
</p>

---

## dbx-plugin-jenkins 是什么？

`dbx-plugin-jenkins` 是一款专为 [DBX](https://dbxio.com) 打造的开源 Jenkins 原生插件，通过零外部依赖的 **Go Native Sidecar** 对接 Jenkins Remote Access API。无需离开 DBX，即可在可视化控制台中完成集群巡检、Folder / Multibranch 流水线浏览、参数化构建、Pipeline Stage 监控与 `progressiveText` 实时日志追尾，并通过 **DBX MCP Server** 将 CI/CD 与发版编排原语安全暴露给 Claude Code、Cursor、Windsurf 等外部 AI 客户端、DBX 内置 AI 助手，以及后续串联 SQL / Nacos / XXL-JOB / Jenkins / ZenTao 的发版编排控制者（Release Manager）插件。

- **Plugin ID**：`io.github.sav7ng.jenkins`
- **External MCP Prefix**：`dbx_jenkins__*`
- **Publisher**：`sav7ng`

## 界面预览

<table>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/images/preview-light.png" alt="集群概览 · 浅色主题" width="100%" />
      <br /><sub><b>集群概览 · 浅色主题</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/images/preview-dark.png" alt="集群概览 · 深色主题" width="100%" />
      <br /><sub><b>集群概览 · 深色主题</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="./docs/images/preview-stage-view.png" alt="流水线 Stage View · 抽屉详情" width="100%" />
      <br /><sub><b>流水线 Stage View · 抽屉详情</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="./docs/images/preview-jobs-dark.png" alt="任务与流水线 · 视图 Tab 与行内 Stage View" width="100%" />
      <br /><sub><b>任务与流水线 · 视图 Tab 与行内 Stage View</b></sub>
    </td>
  </tr>
</table>

<p align="center"><sub>点击任意预览图可查看高清原图。</sub></p>

## 快速开始

### 1. 安装插件

在 **DBX 插件中心（DBX Marketplace）** 中搜索 `sav7ng` 或 `Jenkins` 一键安装正式签名版本，或前往 [GitHub Releases](https://github.com/sav7ng/dbx-plugin-jenkins/releases) 下载对应平台与架构的 `.dbxp` 安装包：

| 平台 | 安装包目标 |
| :--- | :--- |
| Windows x64 | `windows-x64` |
| macOS Apple Silicon | `darwin-arm64` |
| macOS Intel | `darwin-x64` |
| Linux x64 | `linux-x64` |
| Linux ARM64 | `linux-arm64` |

**导入本地未签名开发包时，请先在 DBX 插件中心开启「允许安装未签名开发包」。**

### 2. 配置 Jenkins 连接

在 DBX 侧边栏新建 **Jenkins** 连接：

- **主机或 URL**：填写主机名/IP，或直接粘贴完整的 Jenkins 地址（支持点击「自动探测 Jenkins 路径」自动识别 `/` 与 `/jenkins`）。
- **协议与端口**：默认 `https` / `443` 以加密传输凭据；明文 `http` 仅限可信内网使用（凭据将以明文传输）。
- **用户名 + API Token（推荐）**：在 Jenkins「用户 → 安全 → API Token」生成，官方推荐且免 CSRF Crumb；所有凭据托管于 DBX Secret Store。
- **密码（可选）**：无 API Token 时的备选方式，Sidecar 会自动请求 `/crumbIssuer/api/json` 并在遇到 `403 Invalid Crumb` 时刷新重试一次。
- **会话 Cookie（可选）**：适用于启用 SSO 或反代网关的部署。
- **跳过 TLS 校验**：仅在选择 `https` 时显示，用于内网自签名证书场景（默认关闭）。

### 3. 接入外部 AI（MCP）

在 DBX **设置 → MCP → 能力** 中找到 `Jenkins` 插件，按需勾选工具组并授权 `read` / `write` / `full` 权限后，外部 AI 客户端即可通过 DBX MCP 直接调用 `dbx_jenkins__*` 工具：

- 巡检与排障：`dbx_jenkins__get_dashboard_overview`、`dbx_jenkins__list_jobs`、`dbx_jenkins__list_builds`、`dbx_jenkins__get_build_stages`、`dbx_jenkins__get_build_console_log`
- 构建与节点：`dbx_jenkins__get_job_parameters`、`dbx_jenkins__trigger_build`、`dbx_jenkins__list_queue`、`dbx_jenkins__list_nodes`
- 发版编排原语：`dbx_jenkins__check_node_health`、`dbx_jenkins__get_release_readiness`、`dbx_jenkins__trigger_build_and_wait`、`dbx_jenkins__batch_trigger_builds`

## 核心功能

**控制面板（Workbench）**：基于 React 18 + Ant Design 5 构建，运行在 DBX 沙箱工作台中

- [x] **集群概览（`/`）**：4 项 KPI 卡片、紧凑型零外部依赖 SVG 任务状态分布环形图与双列节点执行器负载图、Kuboard 风格紧凑多列节点网格（支持在线/离线内联筛选）、内存 + `host.storage` SWR 缓存与右上角弱化缓存时间
- [x] **任务与流水线（`/jobs`）**：经典下划线 **视图 Tabs**（支持图钉置顶视图）、Folder / Multibranch 面包屑导航、防抖关键字与有界递归搜索（深度上限 3）、Jenkins 同款 **Stage View 矩阵**（行内展开 + 详情抽屉，支持动态斜条纹进度条、提交徽章与点击阶段查日志）；动态参数化构建弹窗（自动适配 String / Choice / Boolean / Text / Password）
- [x] **侧边栏置顶与执行监控**：原生无边框侧栏内置 **已置顶（PINNED）**（一键切换常用视图、直开任务 Stage View、悬停一键触发构建）与 **构建执行状态（Build Executor Status）**（实时 5s 轮询 `oneOffExecutors` 与 `(part)` 子执行，支持直开控制台与 Popconfirm 中止）
- [x] **队列与构建（`/builds`）**：轻量并发轮询运行中构建与构建队列（5s）、标注 `主控/Pipeline` 与 `(part)`、取消排队/停止构建确认弹窗；内置 `BuildConsoleDrawer` 抽屉集成 Stage 色块与斜条纹进度条、参数/SCM 变更/产物列表与深色终端 `progressiveText` 增量追尾（关键字过滤、复制、下载 `.log`）
- [x] **节点与执行器（`/nodes`）**：支持节点/标签搜索与在线/离线筛选，展开行展示 `oneOffExecutors` + `executors` 可点击构建链接，支持带原因输入的临时下线/恢复上线操作
- [x] **连接与 MCP（`/mcp`）**：连接/CSRF Crumb/维护态诊断，24 个 MCP 工具支持 `toolset` + 关键字检索与一键复制工具名
- [x] **安全与主题适配**：高影响操作配备 Ant Design `Modal`/`Popconfirm` 确认（无顶栏只读锁开关，UI 不提供删除 Job 入口）；内置主题亮度极性校验（仅在 `auto` 模式下透传宿主 token）；实时响应 DBX 浅色/深色主题与 `zh-CN`/`en` 双语切换

**MCP 能力（6 Toolsets · 24 Tools）**：严格按最小权限分级，凭据永不经过模型

| Toolset | 说明 | 工具数量 |
| :--- | :--- | :---: |
| `dashboard` | 控制器版本/停机态、任务与节点概览、视图列表 | 2 |
| `jobs` | 视图/Folder 浏览与有界递归、参数 Schema、构建触发、启停与删除（`full`） | 7 |
| `builds` | 构建历史切片、详情与变更集、`wfapi` 阶段、增量日志、产物、停止与删除（`full`） | 7 |
| `queue` | 构建队列查询与取消排队项 | 2 |
| `nodes` | 节点执行器负载、`check_node_health` 健康门禁与临时上下线 | 3 |
| `release` | `get_release_readiness`、`trigger_build_and_wait`、`batch_trigger_builds` | 3 |

**发版编排原语（面向未来 Manager 控制者插件）**：

| MCP 工具名 | 权限 | 用途 |
| :--- | :---: | :--- |
| `dbx_jenkins__check_node_health` | `read` | 按标签/节点校验在线节点数与空闲执行器是否达标 |
| `dbx_jenkins__get_release_readiness` | `read` | 原子检查控制器非 `quietingDown`、目标任务可构建、节点健康门禁 |
| `dbx_jenkins__trigger_build_and_wait` | `write` | 触发构建 → 队列解析 → 等待终态（上限 600s）→ 返回阶段、产物与脱敏日志尾 |
| `dbx_jenkins__batch_trigger_builds` | `write` | 多服务波次批量触发（并行上限 5 或顺序 + `failFast`）并返回聚合统计 |

**安全加固基线（对齐 DBX Store v0.1.6+ 审计标准）**：

- [x] **SafeHtml 存储型 XSS 防护**：`dompurify`（3.5.2）叠加 `DOMParser` 二次白名单清洗，剥离 C0/C1 控制字符后经 `new URL()` 仅放行 `http:` / `https:`，拦截实体混淆、大小写混淆、`data:` / `blob:` / `file:` / `//`；移除危险属性与禁用标签；链接点击经 `resolveExternalHref` + `host.openUrl` 打开（非白名单降级复制）
- [x] **强制同源重定向校验**：HTTP 客户端与 `detect-endpoint` 均强制 `CheckRedirect` 同源校验（最多 10 跳），跨源跳转剥离 `Authorization` / `Cookie` / `Token` / `Jenkins-Crumb` 及动态 crumbHeader 并拒绝跟随
- [x] **默认 HTTPS 与先脱敏后截断**：默认 `https:443` 并显式提示内网 `http` 风险；所有错误与日志经 `RedactAndTruncate` 结合 `AllSecrets()`（含 API Token、密码、Base64 Basic Auth、运行时 Cookie、Crumb）先脱敏再截断
- [x] **Nested Folder 路径穿越防护**：`EncodeJobPath` 严格拒绝 `.`、`..`、反斜杠、控制字符及编码穿越片段

## DBX 同系列插件

DBX 同系列插件开箱即用，统一融合 DBX 浅/深色主题与最小权限分级的 MCP 工具集，并支持通过 AI 客户端（DBX 内置 AI 助手、Claude Code、Cursor、Windsurf 等）跨插件联动编排，构建一站式研发协作与运维工作台。

| Logo | 插件 | 适用平台 | 核心能力 | MCP 工具 | 状态 |
| :---: | :--- | :--- | :--- | :---: | :---: |
| <a href="https://github.com/sav7ng/dbx-plugin-zentao"><img src="https://raw.githubusercontent.com/sav7ng/dbx-plugin-zentao/main/assets/plugin.svg" width="32" height="32" alt="dbx-plugin-zentao" /></a> | **[dbx-plugin-zentao](https://github.com/sav7ng/dbx-plugin-zentao)** | ZenTao 20.4+ | 我的地盘、工作报告、消息中心、需求/项目/执行/任务工时、Bug 跟踪 | 40 | 已上架 DBX Store |
| <a href="https://github.com/sav7ng/dbx-plugin-xxl-job"><img src="https://raw.githubusercontent.com/sav7ng/dbx-plugin-xxl-job/main/assets/plugin.svg" width="32" height="32" alt="dbx-plugin-xxl-job" /></a> | **[dbx-plugin-xxl-job](https://github.com/sav7ng/dbx-plugin-xxl-job)** | XXL-JOB 2.3.x / 2.4.0 / 3.x | 运行报表、任务调度、Cron 可视化、实时日志、GLUE 与发版编排 | 27 | 已上架 DBX Store |
| <a href="https://github.com/sav7ng/dbx-plugin-jenkins"><img src="./assets/plugin.svg" width="32" height="32" alt="dbx-plugin-jenkins" /></a> | **[dbx-plugin-jenkins](https://github.com/sav7ng/dbx-plugin-jenkins)**（当前项目） | Jenkins 2.x LTS / Weekly | Folder/Multibranch、参数化构建、Stage View、实时日志、发版门禁与波次触发 | 24 | 已上架 DBX Store |
| <a href="https://github.com/sav7ng/dbx-plugin-kubernetes"><img src="https://raw.githubusercontent.com/sav7ng/dbx-plugin-kubernetes/main/assets/plugin.svg" width="32" height="32" alt="dbx-plugin-kubernetes" /></a> | **[dbx-plugin-kubernetes](https://github.com/sav7ng/dbx-plugin-kubernetes)** | Kubernetes 1.24+ | 集群/节点治理、工作负载/回滚/HPA、Pod 日志与终端、端口转发、YAML Diff、Helm/CRD 与发版门禁 | 38 | 已提交 DBX Store |
| 🧩 | **更多研发 / 运维插件** | — | 持续按统一体验与 MCP 联动规范扩展 | — | Coming Soon |

> **跨插件 AI 联动示例**：同时启用 `dbx-plugin-zentao`、`dbx-plugin-jenkins`、`dbx-plugin-kubernetes` 与 `dbx-plugin-xxl-job` 后，可在 AI 客户端一句话串联：**查询禅道待发布任务 → 触发 Jenkins 流水线并等待构建终态 → 执行 Kubernetes 集群门禁与安全滚动更新 → 校验执行器并启停/触发 XXL-JOB 任务、追踪日志 → 回写禅道任务状态、工时与今日日报**。

关注 [github.com/sav7ng](https://github.com/sav7ng) 获取后续同系列 DBX 插件更新。

## 本地开发与打包

```bash
# 1. Go Sidecar 单元测试（含竞态检查）与静态检查
cd backend && go test -v -race ./... && go vet ./...

# 2. 安装、校验并构建 React 工作台（输出到 ui/ 并打印 DBX_UI_BUILD_SUCCESS）
pnpm --dir ui-src install
pnpm --dir ui-src run typecheck
pnpm --dir ui-src run test
pnpm --dir ui-src run build

# 3. 打包当前平台的未签名候选 .dbxp 包
node scripts/package-target.mjs

# 4. 在 macOS/Linux 上交叉打包 Windows x64 本地测试包
node scripts/package-target.mjs --target windows-x64
```

**说明：`node scripts/package-target.mjs` 与 `@dbx-app/plugin-cli package .` 默认构建当前宿主机平台包；正式提交 DBX Store 时通过 `.github/workflows/plugin-release.yml` 在各原生 OS Runner 上分别构建。**

## 生态与相关资源

- **DBX 宿主仓库**：[t8y2/dbx](https://github.com/t8y2/dbx)
- **DBX 官方插件商店**：[t8y2/dbx-store](https://github.com/t8y2/dbx-store)
- **DBX 插件开发文档**：<https://dbxio.com/cn/docs/plugin-development>
- **Jenkins Remote Access API 文档**：<https://www.jenkins.io/doc/book/using/remote-access-api/>

## 许可证

[![license](https://img.shields.io/github/license/sav7ng/dbx-plugin-jenkins.svg?style=flat-square)](./LICENSE)

`dbx-plugin-jenkins` 使用 [Apache-2.0](./LICENSE) 协议开源，请遵守开源协议。

## 贡献

欢迎通过 [Issues](https://github.com/sav7ng/dbx-plugin-jenkins/issues) 反馈问题或提交 Pull Request。提交改动前请确保以下校验全部通过：

1. `cd backend && go test -v -race ./... && go vet ./...`
2. `pnpm --dir ui-src run typecheck && pnpm --dir ui-src run test && pnpm --dir ui-src run build`
3. 严禁提交任何真实内网地址、账号、API Token、密码或 Cookie

<a href="https://github.com/sav7ng/dbx-plugin-jenkins/graphs/contributors"><img src="https://contrib.rocks/image?repo=sav7ng/dbx-plugin-jenkins" alt="Contributors" /></a>
