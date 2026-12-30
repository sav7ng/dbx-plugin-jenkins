# store-packaging Specification

## Purpose
定义 `dbx-plugin-jenkins` 的确定性 `.dbxp` 打包、产物洁净度、五平台发布矩阵与 DBX Store 元数据规范。

## Requirements

### Requirement: 确定性插件包与洁净度约束
`scripts/package-target.mjs` 与 `dbx-plugin.toml` MUST 仅将运行必需文件（`manifest.json`、`bin/<target>/dbx-jenkins[.exe]`、`assets/`、`ui/`、`LICENSE`、`checksums.json`）打入 `.dbxp` 归档。

#### Scenario: 排除开发与工作流目录
- **WHEN** 执行 `node scripts/package-target.mjs` 生成 `.dbxp` 与 `.artifact.json`
- **THEN** 压缩包内 SHALL NOT 包含 `openspec/`、`.agents/`、`ui-src/`、`.git/`、`.dbx-dev/` 或任何敏感文件

### Requirement: 版本号与发布元数据一致性
`manifest.json`、`backend/main.go`（`buildVersion`）、`ui-src/package.json` 与 `.dbx-store.json` 的版本号与 `Apache-2.0` 协议信息 MUST 保持一致。

#### Scenario: 构建产线验证相对资源路径
- **WHEN** CI 执行 `pnpm --dir ui-src run build`
- **THEN** MUST 产出 `ui/index.html` 且引用 `./assets/` 相对路径，并输出 `DBX_UI_BUILD_SUCCESS`
