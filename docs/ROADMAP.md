# gkit Roadmap (`v0.1` – `v1.0`)

本文档记录 `gkit` 的演进路线与架构边界，坚持 **纯 Go 零依赖、跨平台一致体验、低延迟原地补全、脚本友好输出** 四大核心原则。

---

## v0.1（已发布）

- [x] **v0.1.0 核心工作流与多端集成**：32 个子命令单一注册表架构、`gk` 零冲突缩写 + `gXxxx` 小驼峰兼容层 + `--with-g`、分支基准追踪（`branch.<name>.base`）、Windows/macOS 大小写与引用路径冲突检测及归档回滚、Windows VT 彩色与双击防闪退、静态缓存 `gkit setup`、Git Bash 方向键原地彩色补全菜单、PowerShell `--menu-tab`、macOS Zsh/APFS/Bash 3.2/pbcopy 兼容加固。
- [x] **v0.1.1 组合工作流**：新增 `del` (`gDel`)、`clean` (`gClean`)、`save` (`gSave`)，补齐高频日常开发闭环。
- [x] **v0.1.2 原生中英双语（i18n）**：内置零依赖 `zh`/`en` 双语系统（自动识别 OS/Shell 语言，支持 `GKIT_LANG` 覆盖）与 Bash CJK 宽度防折行保护。
- [x] **开源生态配套**：GitHub Pages 官网（`docs/index.html` + 自动部署）、`CHANGELOG.md`、`SECURITY.md`、`AGENTS.md`、Issue 模板与 Scoop 清单。

---

## v0.2（已发布）

- [x] **自定义命令与受控覆盖（Phase 1）**：支持用户级 `commands.json`（`exec` / `steps` / `shell` / `confirm`）、显式 `"override": true` + `--builtin` 逃生通道、受保护元命令锁、系统命令别名黑名单与 `GKIT_CALL_STACK` 防递归保护。
- [x] **外部插件与诊断闭环（Phase 2）**：支持 `PATH` / `GKIT_PLUGIN_DIR` 发现 `gkit-<name>` 插件、新增 `gkit cmd`（`list`/`path`/`init`/`add`/`remove`）与 `gkit doctor`（冲突、插件与静态缓存新鲜度体检）。

---

## v0.3（下一阶段规划）

- [ ] **macOS 真机全链路验收**：完成 Apple Silicon / Intel 上 `install.sh`、Zsh 补全、APFS 冲突归档与双语菜单实测。
- [ ] **更多组合工作流（按需评估）**：
  - `gRename`：一键重命名本地分支、远端分支并同步迁移 `branch.<name>.base` 配置。
  - 可选分支前缀约定（如 `git config gkit.branch.prefix`）。
- [x] **更多包管理器分发清单（仓库内已就绪）**：已补齐 Scoop（`packaging/scoop/gkit.json`）、Homebrew Formula（`packaging/homebrew/gkit.rb`）与 Winget 多文件清单（`packaging/winget/`）；外部发布仅需同步至 `haoyinag/homebrew-tap` 与提 PR 至 `microsoft/winget-pkgs`。

---

## v1.0（长期稳定态）

- [ ] 锁定核心子命令语义、退出码与 `stdout`/`stderr` 脚本契约，进入向后兼容的长期低频维护态。
