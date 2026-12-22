package custom

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/haoyinag/gkit/internal/i18n"
	"github.com/haoyinag/gkit/internal/registry"
)

var windowsPluginExts = map[string]bool{
	".exe": true,
	".cmd": true,
	".bat": true,
	".com": true,
}

func discoverPlugins(
	builtinByLower map[string]registry.CommandSpec,
	customByLower map[string]ResolvedCommand,
	usedAliases map[string]string,
) ([]Plugin, []Diagnostic) {
	var dirs []string
	if envDir := strings.TrimSpace(os.Getenv(EnvPluginDir)); envDir != "" {
		dirs = append(dirs, filepath.SplitList(envDir)...)
	}
	if pathEnv := os.Getenv("PATH"); pathEnv != "" {
		dirs = append(dirs, filepath.SplitList(pathEnv)...)
	}

	seenDirs := make(map[string]bool)
	seenPlugins := make(map[string]Plugin)
	var diags []Diagnostic

	for _, dir := range dirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		cleanDir := filepath.Clean(dir)
		keyDir := cleanDir
		if runtime.GOOS == "windows" {
			keyDir = strings.ToLower(cleanDir)
		}
		if seenDirs[keyDir] {
			continue
		}
		seenDirs[keyDir] = true

		entries, err := os.ReadDir(cleanDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			rawName := entry.Name()
			pluginName, ok := parsePluginFileName(rawName)
			if !ok {
				continue
			}
			fullPath := filepath.Join(cleanDir, rawName)
			if !isExecutableFile(fullPath) {
				continue
			}

			lower := strings.ToLower(pluginName)
			if !validCmdNameRe.MatchString(pluginName) {
				continue
			}
			if _, already := seenPlugins[lower]; already {
				continue
			}

			// Plugins have lowest precedence: never hijack built-in or user-configured commands.
			if registry.ReservedMetaNames[lower] {
				diags = append(diags, Diagnostic{
					Severity: SeverityWarning,
					Name:     pluginName,
					Message:  i18n.Tf("Ignored PATH plugin %s because %q is a protected meta-command.", "已忽略 PATH 插件 %s，因为 %q 是受保护元命令。", fullPath, pluginName),
				})
				continue
			}
			if _, isBuiltin := builtinByLower[lower]; isBuiltin {
				diags = append(diags, Diagnostic{
					Severity: SeverityWarning,
					Name:     pluginName,
					Message:  i18n.Tf("Ignored PATH plugin %s because %q is a built-in command (use commands.json with \"override\": true to replace built-ins).", "已忽略 PATH 插件 %s，因为 %q 是内置命令（如需覆盖请在 commands.json 中显式设置 \"override\": true）。", fullPath, pluginName),
				})
				continue
			}
			if _, isCustom := customByLower[lower]; isCustom {
				diags = append(diags, Diagnostic{
					Severity: SeverityWarning,
					Name:     pluginName,
					Message:  i18n.Tf("Ignored PATH plugin %s because %q is already defined in commands.json.", "已忽略 PATH 插件 %s，因为 %q 已在 commands.json 中定义。", fullPath, pluginName),
				})
				continue
			}

			alias, _ := resolveAlias(pluginName, "", false, "", usedAliases)
			if alias != "" {
				usedAliases[strings.ToLower(alias)] = pluginName
			}

			spec := registry.CommandSpec{
				Name:         pluginName,
				CamelAlias:   alias,
				Category:     registry.CategoryCustom,
				Usage:        fmt.Sprintf("gkit %s [args...]", pluginName),
				Summary:      fmt.Sprintf("External plugin (%s)", filepath.Base(fullPath)),
				SummaryZH:    fmt.Sprintf("外部插件（%s）", filepath.Base(fullPath)),
				ArgRouting:   "All arguments pass verbatim to the external plugin executable.",
				ArgRoutingZH: "所有参数原样透传给外部插件可执行文件。",
				Example:      fmt.Sprintf("gkit %s", pluginName),
				Source:       registry.SourcePlugin,
			}
			seenPlugins[lower] = Plugin{
				Name: pluginName,
				Path: fullPath,
				Spec: spec,
			}
		}
	}

	names := make([]string, 0, len(seenPlugins))
	for k := range seenPlugins {
		names = append(names, k)
	}
	sort.Strings(names)

	out := make([]Plugin, 0, len(names))
	for _, k := range names {
		out = append(out, seenPlugins[k])
	}
	return out, diags
}

func parsePluginFileName(fileName string) (string, bool) {
	const prefix = "gkit-"
	if runtime.GOOS == "windows" {
		lower := strings.ToLower(fileName)
		if !strings.HasPrefix(lower, prefix) {
			return "", false
		}
		ext := strings.ToLower(filepath.Ext(fileName))
		if !windowsPluginExts[ext] {
			return "", false
		}
		base := fileName[len(prefix) : len(fileName)-len(ext)]
		if base == "" {
			return "", false
		}
		return base, true
	}
	if !strings.HasPrefix(fileName, prefix) {
		return "", false
	}
	base := fileName[len(prefix):]
	if base == "" || strings.Contains(base, ".") {
		return "", false
	}
	return base, true
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return info.Mode()&0o111 != 0
}
