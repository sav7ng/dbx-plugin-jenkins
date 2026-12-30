# 验证报告

> 只记录已发生的实施和验证事实；未完成任务或验证失败时必须写“暂不建议归档”。

## 1. 结论

- 归档建议：建议归档 / 暂不建议归档
- 摘要：

## 2. 任务对照

## 3. 自动化验证证据

| 命令 | 结果 | 关键输出 |
|------|------|----------|
| `openspec schema validate jenkins-plugin-workflow` |  |  |
| `openspec validate --specs --strict` |  |  |
| `cd backend && go test -v -race ./... && go vet ./...` |  |  |
| `pnpm --dir ui-src run typecheck && pnpm --dir ui-src run test && pnpm --dir ui-src run build` |  |  |
| `node scripts/package-target.mjs` |  |  |

## 4. 遗留风险与未验证手工项
