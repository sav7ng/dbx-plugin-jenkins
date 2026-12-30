# release-orchestration Specification

## Purpose
定义面向未来 Release Manager 控制者插件的 Jenkins 发版编排原语（原子门禁、节点健康、同步触发等待与波次批量触发）。

## Requirements

### Requirement: 发版前原子就绪度门禁
系统 MUST 提供 `get_release_readiness`（及 `check_node_health`）只读原语，在执行发版前统一核验控制器状态、目标任务与节点执行器健康度。

#### Scenario: 维护模式或空闲执行器不足时阻断
- **WHEN** Jenkins 控制器处于 `quietingDown`、目标 Job 不存在/不可构建，或指定标签节点在线数/空闲执行器低于阈值
- **THEN** `get_release_readiness` MUST 返回 `ready: false` 并在 `blockers` 中列出具体阻塞项

### Requirement: 触发构建并同步等待终态
系统 MUST 提供 `trigger_build_and_wait` 原语，串联排队解析、构建轮询、Pipeline 阶段汇总与控制台日志尾部提取。

#### Scenario: 队列转构建直至终态
- **WHEN** 调用 `trigger_build_and_wait` 触发某任务
- **THEN** 系统 MUST 从 `Location` 提取 `queueId` 并轮询至 `executable.number`（或识别队列取消），再持续轮询构建至 `building == false`（超时上限 600s），返回 `result`、`durationMs`、`stages`、`artifacts` 与脱敏后的 `logTail`

### Requirement: 波次批量触发构建
系统 MUST 提供 `batch_trigger_builds` 原语，支持并发（上限 5）或顺序（支持 `failFast`）触发多个服务任务并返回聚合统计。

#### Scenario: 批量编排返回逐项结果与汇总
- **WHEN** 传入多个 `items`（含可选参数）调用 `batch_trigger_builds`
- **THEN** 系统 MUST 返回 `total`、`triggered`、`succeeded`、`failed`、`aborted`、`timedOut` 计数及每个任务的独立执行结果
