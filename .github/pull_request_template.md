## Summary / 变更摘要

<!-- Describe what this PR changes and why. / 简述本次 PR 的改动内容与动机。 -->

Closes #<!-- issue number if applicable -->

## Type of Change / 变更类型

- [ ] Bug fix (non-breaking change fixing an issue) / Bug 修复
- [ ] New feature or subcommand (non-breaking change adding functionality) / 新功能或子命令
- [ ] Documentation / i18n update / 文档或中英文双语更新
- [ ] Refactor / CI / Maintenance / 重构、CI 或维护性改动
- [ ] Breaking change / 破坏性变更（请在下文说明迁移方式）

## Verification / 验证与测试

<!-- Note the OS / Shell environments you tested on (e.g. Windows PowerShell 5.1, Git Bash, macOS Zsh, Ubuntu Bash). -->

- [ ] `go vet ./...`
- [ ] `go test -v -count=1 ./...`
- [ ] Cross-compilation verified (`windows/amd64`, `darwin/arm64`, `linux/amd64`)

## Checklist / 提交前自查

- [ ] Follows single source of truth (`internal/registry/registry.go`) when adding/changing commands / 新增或修改命令时已遵循单一注册表
- [ ] Preserves clean `stdout` / `stderr` separation and respects `NO_COLOR` / non-TTY / 保持纯净 `stdout`/`stderr` 契约并兼容 `NO_COLOR` 与非 TTY
- [ ] Zero third-party Go dependencies (`go.mod` contains no external `require`) / 保持纯 Go 标准库零外部依赖
- [ ] Updated both `README.md` and `README.zh-CN.md` if command behavior, flags, or shell integration changed / 若涉及命令、参数或 Shell 集成变化，已同步更新中英文 README
- [ ] All examples, tests, and docs use sanitized fictional identities (e.g. `alex`, `maya`, `alex@example.com`) / 示例与测试均已脱敏，无真实个人或公司数据
