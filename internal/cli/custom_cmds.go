package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/haoyinag/gkit/internal/commands"
	"github.com/haoyinag/gkit/internal/custom"
	"github.com/haoyinag/gkit/internal/i18n"
	"github.com/haoyinag/gkit/internal/registry"
	"github.com/haoyinag/gkit/internal/shell"
)

func runCmd(ctx *commands.Context, st *custom.State, args []string) int {
	if len(args) == 0 {
		ctx.PrintUsage("cmd")
		return 1
	}

	sub := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]

	switch sub {
	case "path":
		if st.ConfigPath == "" {
			ctx.UI.Error("%s", i18n.T("Cannot determine commands.json path.", "无法确定 commands.json 路径。"))
			return 1
		}
		fmt.Fprintln(ctx.UI.Out, st.ConfigPath)
		return 0

	case "init":
		if st.ConfigPath == "" {
			ctx.UI.Error("%s", i18n.T("Cannot determine commands.json path.", "无法确定 commands.json 路径。"))
			return 1
		}
		if _, err := os.Stat(st.ConfigPath); err == nil {
			ctx.UI.Info("%s", i18n.Tf("Config already exists: %s", "配置文件已存在：%s", st.ConfigPath))
			return 0
		}
		if err := custom.SaveFile(st.ConfigPath, custom.SampleConfig()); err != nil {
			ctx.UI.Error("%s", i18n.Tf("Failed to create %s: %v", "创建 %s 失败：%v", st.ConfigPath, err))
			return 1
		}
		ctx.UI.OK("%s", i18n.Tf("Created starter config at %s.", "已生成示例配置文件：%s。", st.ConfigPath))
		autoRefreshAfterCmdChange(ctx)
		return 0

	case "list":
		if len(st.Commands) == 0 && len(st.Plugins) == 0 {
			ctx.UI.Info("%s", i18n.Tf("No custom commands or PATH plugins configured yet. Config path: %s", "尚未配置自定义命令或发现 PATH 插件。配置路径：%s", st.ConfigPath))
			ctx.UI.Info("%s", i18n.T("Run `gkit cmd init` to create a starter commands.json.", "可运行 `gkit cmd init` 生成示例 commands.json。"))
			return 0
		}
		if len(st.Commands) > 0 {
			fmt.Fprintln(ctx.UI.Out, i18n.T("Custom commands (commands.json):", "自定义命令（commands.json）："))
			keys := make([]string, 0, len(st.Commands))
			for k := range st.Commands {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				c := st.Commands[k]
				tag := "[custom]"
				if c.Spec.Source == registry.SourceOverride {
					tag = "[override]"
				}
				aliasPart := ""
				if c.Spec.CamelAlias != "" {
					aliasPart = fmt.Sprintf(" (%s)", c.Spec.CamelAlias)
				}
				fmt.Fprintf(ctx.UI.Out, "  %-24s %-10s %s\n", c.Name+aliasPart, tag, c.Spec.LocalizedSummary())
			}
		}
		if len(st.Plugins) > 0 {
			if len(st.Commands) > 0 {
				fmt.Fprintln(ctx.UI.Out)
			}
			fmt.Fprintln(ctx.UI.Out, i18n.T("Discovered PATH plugins (gkit-<name>):", "已发现的 PATH 插件（gkit-<name>）："))
			keys := make([]string, 0, len(st.Plugins))
			for k := range st.Plugins {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				p := st.Plugins[k]
				aliasPart := ""
				if p.Spec.CamelAlias != "" {
					aliasPart = fmt.Sprintf(" (%s)", p.Spec.CamelAlias)
				}
				fmt.Fprintf(ctx.UI.Out, "  %-24s %-10s %s\n", p.Name+aliasPart, "[plugin]", p.Path)
			}
		}
		return 0

	case "add":
		return runCmdAdd(ctx, st, rest)

	case "remove", "rm", "del":
		return runCmdRemove(ctx, st, rest)

	default:
		ctx.UI.Error("%s", i18n.Tf("Unknown cmd subcommand %q (expected: list, path, init, add, remove).", "未知 cmd 子命令 %q（可选：list、path、init、add、remove）。", sub))
		return 1
	}
}

func runCmdAdd(ctx *commands.Context, st *custom.State, args []string) int {
	if len(args) == 0 {
		ctx.PrintUsage("cmd")
		return 1
	}
	name := ""
	override := false
	useShell := false
	alias := ""
	summary := ""
	confirm := ""
	var execArgs []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			execArgs = append(execArgs, args[i+1:]...)
			break
		}
		switch arg {
		case "--override":
			override = true
		case "--shell":
			useShell = true
		case "--alias":
			if i+1 >= len(args) {
				ctx.UI.Error("%s", i18n.T("Missing value for --alias.", "缺少 --alias 参数值。"))
				return 1
			}
			i++
			alias = args[i]
		case "--summary":
			if i+1 >= len(args) {
				ctx.UI.Error("%s", i18n.T("Missing value for --summary.", "缺少 --summary 参数值。"))
				return 1
			}
			i++
			summary = args[i]
		case "--confirm":
			if i+1 >= len(args) {
				ctx.UI.Error("%s", i18n.T("Missing value for --confirm.", "缺少 --confirm 参数值。"))
				return 1
			}
			i++
			confirm = args[i]
		default:
			if strings.HasPrefix(arg, "-") {
				ctx.UI.Error("%s", i18n.Tf("Unknown flag %q for cmd add.", "cmd add 未知参数 %q。", arg))
				return 1
			}
			if name == "" {
				name = arg
			} else {
				execArgs = append(execArgs, args[i:]...)
				i = len(args)
			}
		}
	}

	if name == "" || len(execArgs) == 0 {
		ctx.UI.Error("%s", i18n.T("Usage: gkit cmd add <name> [--override] [--alias gXxx] [--summary \"...\"] [--shell] -- <command...>", "用法：gkit cmd add <名称> [--override] [--alias gXxx] [--summary \"...\"] [--shell] -- <执行命令...>"))
		return 1
	}

	cfg, _, err := custom.LoadFile(st.ConfigPath)
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to read %s: %v", "读取 %s 失败：%v", st.ConfigPath, err))
		return 1
	}

	entry := custom.CommandConfig{
		Alias:    alias,
		Summary:  summary,
		Override: override,
		Confirm:  confirm,
	}
	if useShell {
		entry.Shell = strings.Join(execArgs, " ")
	} else {
		entry.Exec = execArgs
	}
	cfg.Commands[name] = entry

	if err := custom.SaveFile(st.ConfigPath, cfg); err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to save %s: %v", "保存 %s 失败：%v", st.ConfigPath, err))
		return 1
	}

	// Re-validate immediately so conflicts surface right away.
	reloaded := custom.LoadAll()
	for _, d := range reloaded.Diagnostics {
		if strings.EqualFold(d.Name, name) {
			if d.Severity == custom.SeverityError {
				ctx.UI.Error("%s", d.Message)
				return 1
			}
			ctx.UI.Warn("%s", d.Message)
		}
	}
	ctx.UI.OK("%s", i18n.Tf("Saved custom command %q to %s.", "已保存自定义命令 %q 到 %s。", name, st.ConfigPath))
	autoRefreshAfterCmdChange(ctx)
	return 0
}

func runCmdRemove(ctx *commands.Context, st *custom.State, args []string) int {
	if len(args) == 0 {
		ctx.UI.Error("%s", i18n.T("Usage: gkit cmd remove <name>", "用法：gkit cmd remove <命令名>"))
		return 1
	}
	target := strings.TrimSpace(args[0])
	cfg, found, err := custom.LoadFile(st.ConfigPath)
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to read %s: %v", "读取 %s 失败：%v", st.ConfigPath, err))
		return 1
	}
	if !found {
		ctx.UI.Warn("%s", i18n.Tf("Config file %s does not exist.", "配置文件 %s 不存在。", st.ConfigPath))
		return 1
	}
	matchedKey := ""
	for k := range cfg.Commands {
		if strings.EqualFold(k, target) {
			matchedKey = k
			break
		}
	}
	if matchedKey == "" {
		ctx.UI.Warn("%s", i18n.Tf("Custom command %q not found in %s.", "未找到自定义命令 %q（配置文件：%s）。", target, st.ConfigPath))
		return 1
	}
	delete(cfg.Commands, matchedKey)
	if err := custom.SaveFile(st.ConfigPath, cfg); err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to save %s: %v", "保存 %s 失败：%v", st.ConfigPath, err))
		return 1
	}
	ctx.UI.OK("%s", i18n.Tf("Removed custom command %q from %s.", "已移除自定义命令 %q（配置文件：%s）。", matchedKey, st.ConfigPath))
	autoRefreshAfterCmdChange(ctx)
	return 0
}

func autoRefreshAfterCmdChange(ctx *commands.Context) {
	// Reload custom specs into registry before regenerating cached shell scripts.
	reloaded := custom.LoadAll()
	registry.ApplyCustom(reloaded.Specs)
	results, err := shell.RefreshInstalledShells(Version)
	if err != nil {
		ctx.UI.Warn("%s", i18n.Tf("Could not auto-refresh shell cache (%v). Run `gkit setup --refresh` manually.", "自动刷新 Shell 缓存失败（%v），请手动运行 `gkit setup --refresh`。", err))
		return
	}
	refreshed := 0
	for _, r := range results {
		if r.Updated {
			refreshed++
		}
	}
	if refreshed > 0 {
		ctx.UI.Info("%s", i18n.Tf("Auto-refreshed %d shell cache(s). Restart your terminal to activate new aliases.", "已自动刷新 %d 个 Shell 缓存，重启终端即可生效新命令与补全。", refreshed))
	}
}

func runDoctor(ctx *commands.Context, st *custom.State) int {
	exePath, _ := os.Executable()
	fmt.Fprintf(ctx.UI.Out, "gkit version: %s\n", Version)
	if exePath != "" {
		src := commands.DetectInstallSource(exePath)
		fmt.Fprintf(ctx.UI.Out, "executable:   %s (%s)\n", exePath, src)
	}
	fmt.Fprintf(ctx.UI.Out, "locale:       %s\n", i18n.Current())
	fmt.Fprintf(ctx.UI.Out, "config path:  %s", st.ConfigPath)
	if st.ConfigFound {
		fmt.Fprintln(ctx.UI.Out, " (found)")
	} else {
		fmt.Fprintln(ctx.UI.Out, " (not created)")
	}
	fmt.Fprintf(ctx.UI.Out, "commands:     %d built-in, %d custom/override, %d PATH plugins\n",
		len(registry.BuiltinCommands), len(st.Commands), len(st.Plugins))

	// Check PATH for duplicate gkit binaries that could shadow upgrades.
	allExes := commands.FindAllExecutablesInPATH()
	if len(allExes) > 1 {
		fmt.Fprintf(ctx.UI.Out, "PATH copies:  %d found (%s)\n", len(allExes), strings.Join(allExes, ", "))
		ctx.UI.Warn("%s", i18n.Tf("Multiple gkit binaries found on PATH; %s takes precedence. Remove unused copies to avoid stale versions.", "检测到 PATH 中存在多个 gkit 副本，当前优先命中 %s；建议清理多余副本避免版本冲突。", allExes[0]))
	}

	// Check shell cache freshness against both gkit binary version and commands.json.
	shellName := shell.DetectShell()
	if profilePath, err := shell.ProfilePath(shellName); err == nil {
		if cachePath, err := shell.CacheScriptPath(shellName, profilePath); err == nil {
			cacheInfo, cacheErr := os.Stat(cachePath)
			if cacheErr != nil {
				fmt.Fprintf(ctx.UI.Out, "shell cache:  %s (missing; run `gkit setup --with-g`)\n", cachePath)
			} else {
				status := "up to date"
				if meta, found, _ := shell.ReadCacheMeta(cachePath); found {
					if !meta.HasHeader {
						status = "stale (legacy cache without version header; run `gkit setup --refresh`)"
					} else if meta.Version != "" && meta.Version != Version {
						status = fmt.Sprintf("stale (cached for %s, current is %s; run `gkit setup --refresh`)", meta.Version, Version)
					}
				}
				if status == "up to date" && st.ConfigFound {
					if cfgInfo, cfgErr := os.Stat(st.ConfigPath); cfgErr == nil && cfgInfo.ModTime().After(cacheInfo.ModTime()) {
						status = "stale (older than commands.json; run `gkit setup --refresh`)"
					}
				}
				fmt.Fprintf(ctx.UI.Out, "shell cache:  %s (%s)\n", cachePath, status)
			}
		}
	}

	if len(st.Diagnostics) == 0 {
		ctx.UI.OK("%s", i18n.T("No configuration errors or naming conflicts detected.", "未检测到配置错误或命名冲突。"))
		return 0
	}

	fmt.Fprintln(ctx.UI.Out)
	for _, d := range st.Diagnostics {
		if d.Severity == custom.SeverityError {
			ctx.UI.Error("[%s] %s", d.Name, d.Message)
		} else {
			ctx.UI.Warn("[%s] %s", d.Name, d.Message)
		}
	}
	if st.HasErrors() {
		return 1
	}
	return 0
}
