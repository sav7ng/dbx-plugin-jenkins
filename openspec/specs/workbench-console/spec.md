# workbench-console Specification

## Purpose
定义 `dbx-plugin-jenkins` 沙箱工作台的页面结构、Folder/Multibranch 浏览、动态参数化构建、实时增量日志、主题极性保护与富文本 XSS 安全规范。

## Requirements

### Requirement: 沙箱路由与安全渲染
前端工作台 MUST 运行在 DBX 沙箱内，使用 `MemoryRouter`、相对构建路径 `base: "./"`，且禁止原生浏览器弹窗与外部 CDN 资源；所有外部 HTML 片段 MUST 经 `SafeHtml` 清洗渲染。

#### Scenario: 阻断存储型 XSS 与非法协议链接
- **WHEN** Job 或参数描述中包含实体混淆 `java&#9;script:`、大小写混淆、`data:`、`blob:`、`file:`、`//` 协议相对 URL 或 `<script>`/`<iframe>`/`<svg>`/`<math>`/`<form>`/`on*`/`style`/`srcset`/`ping`/`xlink:href`/`formaction`/`target`
- **THEN** `sanitizeHtml` MUST 在 `DOMPurify` + `DOMParser` 二次白名单清洗中剥离危险内容，且链接点击 MUST 经 `resolveExternalHref` 校验并通过 `host.openUrl` 打开（非白名单降级为复制链接）

### Requirement: 主题极性校验与双语支持
工作台 MUST 实时响应 DBX 浅色/深色主题与 `zh-CN`/`en` 语言切换，并内置亮度极性防护避免黑白拼接错乱。

#### Scenario: 仅 auto 模式透传宿主颜色变量
- **WHEN** 用户手动切换为 `light` 或 `dark` 模式，或宿主 token 亮度与目标明暗极性不一致
- **THEN** `buildAdminTheme` MUST 拒绝不匹配的表面/边框/主色 token，保持一致的高对比视觉层级

### Requirement: 高影响操作确认与危险边界
工作台 SHALL NOT 设置顶栏只读锁定开关，也不提供删除 Job 的 UI 入口；所有高影响操作 MUST 通过 Ant Design `Modal` 或 `Popconfirm` 二次确认。

#### Scenario: 触发构建、启用禁用、中止与节点上下线受确认保护
- **WHEN** 用户尝试中止运行中构建、取消排队项、启用/禁用任务或下线节点
- **THEN** 界面 MUST 先弹出确认提示或带原因输入的模态框，确认后才调用对应 Sidecar RPC

### Requirement: 主流程视图与 SWR 缓存体验
工作台 MUST 提供集群概览（`/`）、任务与流水线（`/jobs`）、队列与构建（`/builds`）、节点与执行器（`/nodes`）以及连接与 MCP（`/mcp`）五个核心视图。

#### Scenario: 集群概览 SWR 缓存与紧凑节点网格
- **WHEN** 用户打开集群概览页面
- **THEN** 页面 MUST 优先呈现内存或 `host.storage` 缓存数据并在右上角以低存在感样式展示缓存时间，同时异步刷新最新 KPI、SVG 状态图表与 Kuboard 风格紧凑节点网格

#### Scenario: 动态参数化构建与实时增量日志
- **WHEN** 用户点击构建任务或查看构建控制台日志
- **THEN** 系统 MUST 动态拉取 `ParametersDefinitionProperty` 渲染对应控件，并在抽屉内通过 `progressiveText` 实现增量追尾、关键字过滤、复制与 `.log` 下载
