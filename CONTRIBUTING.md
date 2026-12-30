# 参与贡献

感谢你愿意改进 NextOpsX。提交 Issue 或 PR 前，请先阅读以下约定。

## 开发环境

- Go 1.27.3+（见 `go.mod`）
- Linux 桌面需要 GTK 运行库；托盘需要 `libayatana-appindicator3`
- 克隆后启用提交信息钩子（过滤 AI 工具署名/生成声明）：

```bash
git config core.hooksPath .githooks
```

## 本地运行与检查

```bash
go run .                 # 运行应用
go tool mygo dev         # 开发热重载
go build ./...
go test ./...
go vet ./...
go tool mygo vet .
```

提交 PR 前请确保 `go build ./...`、`go test ./...` 与 `go vet ./...` 通过。

## 代码约定

- 界面状态与动作放在 `ui/state`，不直接做渲染或 I/O；功能服务放在 `service/`，连接器与领域模型放在 `domain/`，持久化放在 `store/`。
- 界面文案统一走 `i18n` 的 `zh-CN` / `en-US` 目录，新增或修改文案时两边同步。
- 涉及 UI 的改动请在 PR 描述中附上截图或录屏（直接作为 PR 附件上传即可，无需提交到仓库）。
- 避免引入不必要的依赖；涉及新依赖时请在 PR 中说明用途。

## 提交信息

建议使用 `type(scope): 简述` 的形式，例如：

```text
feat(sftp): 新增远端文件变更提示
fix(db): 修复结果网格分页错位
docs(readme): 补充截图与架构说明
```

仓库的 `.githooks/commit-msg` 会自动过滤 AI 工具署名与生成声明，请不要在提交信息中添加此类内容。

## 提交 Pull Request

- 一个 PR 聚焦一个主题，避免混入无关重构。
- 说明改动内容、原因与验证方式（命令输出或截图）。
- 如涉及界面行为变化，请同步更新 `CHANGELOG.md` 或说明是否需要更新。
- 如发现安全问题，请不要提交公开 PR，按 [SECURITY.md](SECURITY.md) 私密报告。

## 许可证

提交贡献即表示你同意按 [MIT License](LICENSE) 授权你的贡献。
