# 产品与交互设计

> 至少必须做：覆盖入口、用户路径、状态矩阵、危险操作确认弹窗（无顶栏只读保护开关、UI 不提供删除 Job）、主题极性校验、双语与无障碍。  
> 对齐 `abcy` Ant Design 5 极简后台规范与 DBX 沙箱约束。

## 1. 入口与用户路径

## 2. 页面状态矩阵（加载 / 空 / 错误 / 成功）

## 3. 高影响操作确认与危险边界

- 无顶栏只读锁开关确认：
- Modal / Popconfirm 守护的操作清单：
- UI 不提供删除 Job 确认：

## 4. 关键交互核查

- Folder / Multibranch 面包屑导航与有界递归搜索：
- 表格显式列宽 + `scroll.x` + `ellipsis` / `Tooltip`：
- Kuboard 风格紧凑节点网格与 SWR 缓存弱化时间戳：
- 动态参数化构建弹窗与 `progressiveText` 增量终端抽屉：

## 5. 主题极性校验与国际化

- `themeMode === 'auto'` 透传与亮度极性防护：
- `zh-CN` / `en` 关键文案对照：
- 无障碍（`aria-label`、键盘焦点、`prefers-reduced-motion`）：
