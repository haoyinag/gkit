package cli

import (
	"fmt"
	"strings"

	"github.com/haoyinag/gkit/internal/commands"
	"github.com/haoyinag/gkit/internal/custom"
	"github.com/haoyinag/gkit/internal/i18n"
	"github.com/haoyinag/gkit/internal/registry"
	"github.com/haoyinag/gkit/internal/shell"
	"github.com/haoyinag/gkit/internal/ui"
)

// Version is overridden at build time via -ldflags "-X github.com/haoyinag/gkit/internal/cli.Version=..."
var Version = "0.1.0-dev"

// Run executes gkit with the given arguments and returns the process exit code.
func Run(ctx *commands.Context, args []string) int {
	commands.CleanupStaleOldBinary()

	forceBuiltin := false
	if len(args) > 0 && args[0] == "--builtin" {
		forceBuiltin = true
		args = args[1:]
	}

	customState := custom.LoadAll()
	if forceBuiltin {
		registry.ResetCustom()
	} else {
		registry.ApplyCustom(customState.Specs)
	}

	if len(args) == 0 {
		if ui.IsStandaloneConsole() {
			code := runMenu(ctx)
			ctx.UI.WaitForEnter()
			return code
		}
		return commands.List(ctx, nil)
	}

	sub := args[0]
	rest := args[1:]

	switch strings.ToLower(sub) {
	case "-h", "--help", "help":
		return runHelp(ctx, rest)
	case "-v", "--version", "version":
		fmt.Fprintf(ctx.UI.Out, "gkit %s\n", Version)
		return 0
	}

	// Surface custom config errors to stderr (never stdout) except on machine-output or dedicated diagnostic commands.
	subLower := strings.ToLower(sub)
	if !forceBuiltin && customState.HasErrors() && subLower != "doctor" && subLower != "cmd" && subLower != "complete" && subLower != "current" && subLower != "base" && subLower != "path" {
		for _, d := range customState.Diagnostics {
			if d.Severity == custom.SeverityError {
				ctx.UI.Warn("%s", d.Message)
			}
		}
	}

	var (
		spec registry.CommandSpec
		ok   bool
	)
	if forceBuiltin {
		spec, ok = registry.FindBuiltin(sub)
	} else {
		spec, ok = registry.Find(sub)
	}
	if !ok {
		ctx.UI.Error("%s", i18n.Tf("Unknown command %q. Run `gkit list` to see available commands.", "未知命令 %q，请运行 `gkit list` 查看可用命令。", sub))
		return 2
	}

	if hasHelpFlag(rest) && spec.Source == registry.SourceBuiltin && spec.Name != "send" && spec.Name != "push" && spec.Name != "publish" && spec.Name != "force" && spec.Name != "update" && spec.Name != "pick" {
		printCommandHelp(ctx, spec)
		return 0
	}

	if !forceBuiltin {
		switch spec.Source {
		case registry.SourceCustom, registry.SourceOverride:
			if resolved, exists := customState.Commands[strings.ToLower(spec.Name)]; exists {
				return custom.RunCustom(ctx, resolved, rest, func(innerArgs []string) int {
					return Run(ctx, innerArgs)
				})
			}
		case registry.SourcePlugin:
			if plugin, exists := customState.Plugins[strings.ToLower(spec.Name)]; exists {
				return custom.RunPlugin(ctx, plugin, rest)
			}
		}
	}

	switch spec.Name {
	case "current":
		return commands.Current(ctx, rest)
	case "branch":
		return commands.Branch(ctx, rest)
	case "base":
		return commands.Base(ctx, rest)
	case "latest":
		return commands.Latest(ctx, rest)
	case "new":
		return commands.New(ctx, rest)
	case "change":
		return commands.Change(ctx, rest)
	case "local":
		return commands.Local(ctx, rest)
	case "del":
		return commands.Del(ctx, rest)
	case "clean":
		return commands.Clean(ctx, rest)
	case "copy":
		return commands.Copy(ctx, rest)
	case "path":
		return commands.Path(ctx, rest)
	case "merge":
		return commands.Merge(ctx, rest)
	case "update":
		return commands.Update(ctx, rest)
	case "pick":
		return commands.Pick(ctx, rest)
	case "send":
		return commands.Send(ctx, rest)
	case "push":
		return commands.Push(ctx, rest)
	case "publish":
		return commands.Publish(ctx, rest)
	case "force":
		return commands.Force(ctx, rest)
	case "status":
		return commands.Status(ctx, rest)
	case "diff":
		return commands.Diff(ctx, rest)
	case "stage":
		return commands.Stage(ctx, rest)
	case "commit":
		return commands.Commit(ctx, rest)
	case "save":
		return commands.Save(ctx, rest)
	case "stash":
		return commands.Stash(ctx, rest)
	case "last":
		return commands.Last(ctx, rest)
	case "log":
		return commands.Log(ctx, rest)
	case "show":
		return commands.Show(ctx, rest)
	case "graph":
		return commands.Graph(ctx, rest)
	case "undo":
		return commands.Undo(ctx, rest)
	case "list":
		return commands.List(ctx, rest)
	case "menu":
		return runMenu(ctx)
	case "setup":
		return runSetup(ctx, rest)
	case "upgrade":
		return commands.Upgrade(ctx, rest, Version)
	case "init":
		return runInit(ctx, rest)
	case "complete":
		return runComplete(ctx, rest)
	case "cmd":
		return runCmd(ctx, customState, rest)
	case "doctor":
		return runDoctor(ctx, customState)
	default:
		ctx.UI.Error("Command %q is not wired.", spec.Name)
		return 1
	}
}

func hasHelpFlag(args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			return true
		}
	}
	return false
}

func runHelp(ctx *commands.Context, args []string) int {
	if len(args) > 0 {
		if spec, ok := registry.Find(args[0]); ok {
			printCommandHelp(ctx, spec)
			return 0
		}
		ctx.UI.Error("Unknown command %q.", args[0])
		return 2
	}
	return commands.List(ctx, nil)
}

func printCommandHelp(ctx *commands.Context, spec registry.CommandSpec) {
	fmt.Fprintf(ctx.UI.Out, "%s — %s\n", spec.Name, spec.LocalizedSummary())
	if spec.CamelAlias != "" {
		fmt.Fprintf(ctx.UI.Out, "%s %s\n", i18n.T("Compat alias:", "兼容别名："), spec.CamelAlias)
	}
	fmt.Fprintf(ctx.UI.Out, "%s %s\n", i18n.T("Usage:       ", "用法："), spec.Usage)
	fmt.Fprintf(ctx.UI.Out, "%s %s\n", i18n.T("Arguments:   ", "参数说明："), spec.LocalizedArgRouting())
	fmt.Fprintf(ctx.UI.Out, "%s %s\n", i18n.T("Example:     ", "示例："), spec.Example)
}

func runSetup(ctx *commands.Context, args []string) int {
	shellName := ""
	printOnly := false
	removeMode := false
	refreshMode := false
	allShells := false
	opts := shell.InitOptions{
		WithG:     false,
		WithCamel: true,
		MenuTab:   true,
		Version:   Version,
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--with-g":
			opts.WithG = true
		case "--no-camel":
			opts.WithCamel = false
		case "--with-camel":
			opts.WithCamel = true
		case "--menu-tab":
			opts.MenuTab = true
		case "--no-menu-tab":
			opts.MenuTab = false
		case "--print":
			printOnly = true
		case "--remove", "--uninstall":
			removeMode = true
		case "--refresh":
			refreshMode = true
		case "--all":
			allShells = true
		case "--shell":
			if i+1 >= len(args) {
				ctx.UI.Error("Missing value for --shell.")
				return 1
			}
			i++
			shellName = args[i]
		default:
			if strings.HasPrefix(arg, "--shell=") {
				shellName = strings.TrimPrefix(arg, "--shell=")
			} else if strings.HasPrefix(arg, "-") {
				ctx.UI.Error("Unknown flag %q for setup.", arg)
				return 1
			} else if shellName == "" {
				shellName = arg
			}
		}
	}

	if refreshMode {
		results, err := shell.RefreshInstalledShells(Version)
		if err != nil {
			ctx.UI.Error("%s", i18n.Tf("Failed to refresh shell caches: %v", "刷新 Shell 缓存失败：%v", err))
			return 1
		}
		if len(results) == 0 {
			ctx.UI.Info("%s", i18n.T("No existing gkit shell caches found. Run `gkit setup --with-g` to configure your shell.", "未检测到已配置的 Shell 缓存，可运行 `gkit setup --with-g` 初始化配置。"))
			return 0
		}
		for _, r := range results {
			if r.Updated {
				ctx.UI.OK("%s", i18n.Tf("Refreshed %s cache: %s", "已刷新 %s 缓存：%s", r.Shell, r.CachePath))
			} else {
				ctx.UI.Info("%s", i18n.Tf("%s cache is already up to date: %s", "%s 缓存已是最新：%s", r.Shell, r.CachePath))
			}
		}
		ctx.UI.Info("%s", i18n.T("Restart your terminal (or re-source the cache script) for updated completions to take effect.", "重启终端（或重新加载缓存脚本）即可生效最新命令与补全。"))
		return 0
	}

	if removeMode {
		targets := []string{}
		if allShells {
			targets = shell.KnownShells()
		} else {
			if shellName == "" || strings.EqualFold(shellName, "auto") {
				shellName = shell.DetectShell()
			}
			targets = []string{shellName}
		}
		anyRemoved := false
		seenProfile := make(map[string]bool)
		for _, sh := range targets {
			profilePath, err := shell.ProfilePath(sh)
			if err != nil {
				continue
			}
			cachePath, err := shell.CacheScriptPath(sh, profilePath)
			if err != nil {
				continue
			}
			key := strings.ToLower(profilePath + "|" + cachePath)
			if seenProfile[key] {
				continue
			}
			seenProfile[key] = true

			rmProfile, rmCache, err := shell.RemoveProfile(sh, profilePath, cachePath)
			if err != nil {
				ctx.UI.Error("%s", i18n.Tf("Failed to remove %s setup: %v", "移除 %s 配置失败：%v", sh, err))
				return 1
			}
			if rmProfile || rmCache {
				anyRemoved = true
				ctx.UI.OK("%s", i18n.Tf("Removed gkit integration for %s (profile: %s, cache: %s).", "已移除 %s 的 gkit 集成（配置：%s，缓存：%s）。", sh, profilePath, cachePath))
			}
		}
		if !anyRemoved {
			ctx.UI.Info("%s", i18n.T("No gkit shell integration found to remove.", "未检测到需要移除的 gkit Shell 集成配置。"))
		} else {
			ctx.UI.Info("%s", i18n.T("Custom commands (commands.json) were preserved. Restart your terminal to clear active shell functions.", "已保留自定义命令配置（commands.json）。请重启终端以清除当前会话中的旧函数。"))
		}
		return 0
	}

	targets := []string{}
	if allShells {
		targets = shell.KnownShells()
	} else {
		if shellName == "" || strings.EqualFold(shellName, "auto") {
			shellName = shell.DetectShell()
		}
		targets = []string{shellName}
	}

	seenCache := make(map[string]bool)
	lastCachePath := ""
	for _, targetShell := range targets {
		profilePath, err := shell.ProfilePath(targetShell)
		if err != nil {
			if allShells {
				continue
			}
			ctx.UI.Error("%s.", err.Error())
			return 1
		}
		cachePath, err := shell.CacheScriptPath(targetShell, profilePath)
		if err != nil {
			if allShells {
				continue
			}
			ctx.UI.Error("%s.", err.Error())
			return 1
		}
		key := strings.ToLower(cachePath)
		if seenCache[key] {
			continue
		}
		seenCache[key] = true

		initScript, err := shell.GenerateInit(targetShell, opts)
		if err != nil {
			ctx.UI.Error("%s.", err.Error())
			return 1
		}
		initLine, err := shell.InitLine(targetShell, opts)
		if err != nil {
			ctx.UI.Error("%s.", err.Error())
			return 1
		}
		if printOnly {
			ctx.UI.Info("%s", i18n.Tf("Target profile (%s): %s", "目标配置文件 (%s)：%s", targetShell, profilePath))
			ctx.UI.Info("%s", i18n.Tf("Cached init script: %s", "静态缓存脚本：%s", cachePath))
			fmt.Fprint(ctx.UI.Out, shell.FormatProfileBlock(initLine))
			continue
		}
		updated, err := shell.SetupProfile(targetShell, profilePath, cachePath, initScript, initLine)
		if err != nil {
			if allShells {
				ctx.UI.Warn("%s", i18n.Tf("Skipped %s (%v).", "跳过 %s（%v）。", targetShell, err))
				continue
			}
			ctx.UI.Error("%s", i18n.Tf("Failed to update %s: %v", "更新 %s 失败：%v", profilePath, err))
			return 1
		}
		lastCachePath = cachePath
		if updated {
			ctx.UI.OK("%s", i18n.Tf("Configured %s in %s (cached script: %s).", "已完成 %s 配置：%s（缓存脚本：%s）。", targetShell, profilePath, cachePath))
		} else {
			ctx.UI.Info("%s", i18n.Tf("%s is already up to date in %s.", "%s 配置已是最新：%s。", targetShell, profilePath))
		}
	}
	if printOnly {
		return 0
	}
	var enabled []string
	enabled = append(enabled, "gkit", "gk")
	if opts.WithG {
		enabled = append(enabled, "g")
	}
	if opts.WithCamel {
		enabled = append(enabled, "gXxxx")
	}
	if opts.MenuTab {
		enabled = append(enabled, "Tab=MenuComplete")
	}
	ctx.UI.Info("%s %s", i18n.T("Enabled:", "已启用："), strings.Join(enabled, ", "))
	if lastCachePath != "" {
		ctx.UI.Info("%s . \"%s\"", i18n.T("Restart your terminal to activate, or run:", "重启终端即可生效，或立即执行："), lastCachePath)
	}
	ctx.UI.Info("%s", i18n.T("Quick start: `gkit list` (commands) | `gkit menu` (interactive) | `gkit doctor` (health check)", "快速上手：`gkit list`（命令清单）| `gkit menu`（交互菜单）| `gkit doctor`（环境体检）"))
	return 0
}

func runInit(ctx *commands.Context, args []string) int {
	if len(args) == 0 {
		ctx.PrintUsage("init")
		return 1
	}
	shellName := ""
	opts := shell.InitOptions{
		WithG:     false,
		WithCamel: true,
		MenuTab:   true,
		Version:   Version,
	}
	for _, arg := range args {
		switch arg {
		case "--with-g":
			opts.WithG = true
		case "--no-camel":
			opts.WithCamel = false
		case "--with-camel":
			opts.WithCamel = true
		case "--menu-tab":
			opts.MenuTab = true
		case "--no-menu-tab":
			opts.MenuTab = false
		default:
			if strings.HasPrefix(arg, "-") {
				ctx.UI.Error("Unknown flag %q for init.", arg)
				return 1
			}
			if shellName == "" {
				shellName = arg
			}
		}
	}
	if shellName == "" {
		ctx.UI.Error("Missing shell name (bash, zsh, powershell, cmd, clink).")
		return 1
	}
	script, err := shell.GenerateInit(shellName, opts)
	if err != nil {
		ctx.UI.Error("%s.", err.Error())
		return 1
	}
	fmt.Fprint(ctx.UI.Out, script)
	return 0
}

func runComplete(ctx *commands.Context, args []string) int {
	camel := false
	branches := false
	prefix := ""

	for _, arg := range args {
		switch arg {
		case "--camel":
			camel = true
		case "--branches":
			branches = true
		default:
			if !strings.HasPrefix(arg, "-") && prefix == "" {
				prefix = arg
			}
		}
	}

	if branches {
		local, err := ctx.Git.LocalBranches()
		if err != nil {
			return 0
		}
		lower := strings.ToLower(prefix)
		for _, b := range local {
			if strings.HasPrefix(strings.ToLower(b), lower) {
				fmt.Fprintln(ctx.UI.Out, b)
			}
		}
		return 0
	}

	for _, c := range shell.MatchCandidates(prefix, camel) {
		fmt.Fprintln(ctx.UI.Out, c)
	}
	return 0
}

func runMenu(ctx *commands.Context) int {
	var options []ui.SelectOption
	var specs []registry.CommandSpec
	for _, spec := range registry.Commands {
		if spec.Name == "menu" || spec.Name == "complete" || spec.Name == "init" {
			continue
		}
		label := spec.Name
		if spec.CamelAlias != "" {
			label = fmt.Sprintf("%s (%s)", spec.Name, spec.CamelAlias)
		}
		options = append(options, ui.SelectOption{
			Value: spec.Name,
			Label: label,
			Desc:  spec.LocalizedSummary(),
		})
		specs = append(specs, spec)
	}

	selected, ok, err := ctx.UI.SelectOptions(i18n.T("gkit interactive menu", "gkit 交互式命令菜单"), options)
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Menu failed: %v", "菜单运行失败：%v", err))
		return 1
	}
	if !ok {
		ctx.UI.Info("%s", i18n.T("Cancelled.", "已取消。"))
		return 0
	}

	for _, chosen := range specs {
		if chosen.Name == selected {
			switch chosen.Name {
			case "current", "branch", "base", "del", "clean", "copy", "path", "status", "diff", "stash", "last", "list", "update", "send", "push", "publish", "force", "undo", "log", "graph", "change", "version":
				return Run(ctx, []string{chosen.Name})
			default:
				printCommandHelp(ctx, chosen)
				return 0
			}
		}
	}
	return 0
}
