package cli

import (
	"fmt"
	"strings"

	"github.com/haoyinag/gkit/internal/commands"
	"github.com/haoyinag/gkit/internal/registry"
	"github.com/haoyinag/gkit/internal/shell"
	"github.com/haoyinag/gkit/internal/ui"
)

// Version is overridden at build time via -ldflags "-X github.com/haoyinag/gkit/internal/cli.Version=..."
var Version = "0.1.0-dev"

// Run executes gkit with the given arguments and returns the process exit code.
func Run(ctx *commands.Context, args []string) int {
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

	spec, ok := registry.Find(sub)
	if !ok {
		ctx.UI.Error("Unknown command %q. Run `gkit list` to see available commands.", sub)
		return 2
	}

	if hasHelpFlag(rest) && spec.Name != "send" && spec.Name != "push" && spec.Name != "publish" && spec.Name != "force" && spec.Name != "update" && spec.Name != "pick" {
		printCommandHelp(ctx, spec)
		return 0
	}

	switch spec.Name {
	case "current":
		return commands.Current(ctx, rest)
	case "branch":
		return commands.Branch(ctx, rest)
	case "base":
		return commands.Base(ctx, rest)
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
	case "init":
		return runInit(ctx, rest)
	case "complete":
		return runComplete(ctx, rest)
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
	fmt.Fprintf(ctx.UI.Out, "%s — %s\n", spec.Name, spec.Summary)
	if spec.CamelAlias != "" {
		fmt.Fprintf(ctx.UI.Out, "Compat alias: %s\n", spec.CamelAlias)
	}
	fmt.Fprintf(ctx.UI.Out, "Usage:        %s\n", spec.Usage)
	fmt.Fprintf(ctx.UI.Out, "Arguments:    %s\n", spec.ArgRouting)
	fmt.Fprintf(ctx.UI.Out, "Example:      %s\n", spec.Example)
}

func runSetup(ctx *commands.Context, args []string) int {
	shellName := ""
	printOnly := false
	opts := shell.InitOptions{
		WithG:     false,
		WithCamel: true,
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
		case "--print":
			printOnly = true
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

	if shellName == "" || strings.EqualFold(shellName, "auto") {
		shellName = shell.DetectShell()
	}

	profilePath, err := shell.ProfilePath(shellName)
	if err != nil {
		ctx.UI.Error("%s.", err.Error())
		return 1
	}
	cachePath, err := shell.CacheScriptPath(shellName, profilePath)
	if err != nil {
		ctx.UI.Error("%s.", err.Error())
		return 1
	}
	initScript, err := shell.GenerateInit(shellName, opts)
	if err != nil {
		ctx.UI.Error("%s.", err.Error())
		return 1
	}
	initLine, err := shell.InitLine(shellName, opts)
	if err != nil {
		ctx.UI.Error("%s.", err.Error())
		return 1
	}
	if printOnly {
		ctx.UI.Info("Target profile (%s): %s", shellName, profilePath)
		ctx.UI.Info("Cached init script: %s", cachePath)
		fmt.Fprint(ctx.UI.Out, shell.FormatProfileBlock(initLine))
		return 0
	}
	updated, err := shell.SetupProfile(shellName, profilePath, cachePath, initScript, initLine)
	if err != nil {
		ctx.UI.Error("Failed to update %s: %v", profilePath, err)
		return 1
	}
	if updated {
		ctx.UI.OK("Configured %s in %s (cached script: %s).", shellName, profilePath, cachePath)
	} else {
		ctx.UI.Info("%s is already up to date in %s.", shellName, profilePath)
	}
	ctx.UI.Info("Restart your terminal to activate, or run: . \"%s\"", cachePath)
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
			Desc:  spec.Summary,
		})
		specs = append(specs, spec)
	}

	selected, ok, err := ctx.UI.SelectOptions("gkit interactive menu", options)
	if err != nil {
		ctx.UI.Error("Menu failed: %v", err)
		return 1
	}
	if !ok {
		ctx.UI.Info("Cancelled.")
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
