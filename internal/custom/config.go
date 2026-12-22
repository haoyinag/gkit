package custom

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/haoyinag/gkit/internal/i18n"
	"github.com/haoyinag/gkit/internal/registry"
)

const (
	EnvConfigDir = "GKIT_CONFIG_DIR"
	EnvPluginDir = "GKIT_PLUGIN_DIR"
	ConfigFile   = "commands.json"
)

var (
	validCmdNameRe   = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)
	validAliasNameRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)
)

// FileConfig is the JSON schema for user-defined commands.
type FileConfig struct {
	Commands map[string]CommandConfig `json:"commands"`
}

// CommandConfig defines a single user-defined or overriding command.
type CommandConfig struct {
	Alias            string     `json:"alias,omitempty"`
	Summary          string     `json:"summary,omitempty"`
	SummaryZH        string     `json:"summary_zh,omitempty"`
	Usage            string     `json:"usage,omitempty"`
	Example          string     `json:"example,omitempty"`
	Override         bool       `json:"override,omitempty"`
	CompleteBranches bool       `json:"complete_branches,omitempty"`
	Confirm          string     `json:"confirm,omitempty"`
	Exec             []string   `json:"exec,omitempty"`
	Steps            [][]string `json:"steps,omitempty"`
	Shell            string     `json:"shell,omitempty"`
}

// Severity classifies a configuration diagnostic.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Diagnostic reports a non-fatal or rejected issue in custom command/plugin resolution.
type Diagnostic struct {
	Severity Severity
	Name     string
	Message  string
}

// ResolvedCommand is a validated custom command ready for execution.
type ResolvedCommand struct {
	Name   string
	Config CommandConfig
	Spec   registry.CommandSpec
}

// Plugin represents an executable `gkit-<name>` discovered on PATH or GKIT_PLUGIN_DIR.
type Plugin struct {
	Name string
	Path string
	Spec registry.CommandSpec
}

// State holds the complete resolved custom configuration and discovered plugins.
type State struct {
	ConfigPath  string
	ConfigFound bool
	Commands    map[string]ResolvedCommand // keyed by lowercase command name
	Plugins     map[string]Plugin          // keyed by lowercase plugin name
	Specs       []registry.CommandSpec     // ordered specs to apply to registry
	Diagnostics []Diagnostic
}

// HasErrors returns true if any diagnostic has error severity.
func (s *State) HasErrors() bool {
	for _, d := range s.Diagnostics {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

// ConfigDir resolves the directory storing commands.json.
func ConfigDir() (string, error) {
	if env := strings.TrimSpace(os.Getenv(EnvConfigDir)); env != "" {
		return env, nil
	}
	if runtime.GOOS == "windows" {
		if appData := strings.TrimSpace(os.Getenv("APPDATA")); appData != "" {
			return filepath.Join(appData, "gkit"), nil
		}
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "gkit"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "gkit"), nil
}

// ConfigPath returns the absolute path to commands.json.
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ConfigFile), nil
}

// LoadFile reads and parses commands.json (stripping UTF-8 BOM if present).
func LoadFile(path string) (FileConfig, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return FileConfig{Commands: map[string]CommandConfig{}}, false, nil
		}
		return FileConfig{}, false, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if len(bytes.TrimSpace(raw)) == 0 {
		return FileConfig{Commands: map[string]CommandConfig{}}, true, nil
	}
	var cfg FileConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return FileConfig{}, true, err
	}
	if cfg.Commands == nil {
		cfg.Commands = map[string]CommandConfig{}
	}
	return cfg, true, nil
}

// SaveFile atomically writes commands.json with formatted JSON.
func SaveFile(path string, cfg FileConfig) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if cfg.Commands == nil {
		cfg.Commands = map[string]CommandConfig{}
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// SampleConfig returns a starter commands.json template with safe, fictional examples.
func SampleConfig() FileConfig {
	return FileConfig{
		Commands: map[string]CommandConfig{
			"sync": {
				Alias:     "gSync",
				Summary:   "Fetch/pull current branch and merge base branch",
				SummaryZH: "拉取当前分支最新代码并合并基线分支",
				Steps: [][]string{
					{"gkit", "update"},
					{"gkit", "merge"},
				},
			},
			"shortlog": {
				Alias:     "gShortlog",
				Summary:   "Show commit count per contributor",
				SummaryZH: "按贡献者统计提交次数",
				Exec:      []string{"git", "shortlog", "-sn"},
			},
		},
	}
}

// LoadAll resolves commands.json and PATH plugins against built-in commands with full conflict checks.
func LoadAll() *State {
	st := &State{
		Commands: make(map[string]ResolvedCommand),
		Plugins:  make(map[string]Plugin),
	}

	path, err := ConfigPath()
	if err != nil {
		st.Diagnostics = append(st.Diagnostics, Diagnostic{
			Severity: SeverityWarning,
			Message:  i18n.Tf("Cannot resolve config directory: %v", "无法确定配置目录：%v", err),
		})
	} else {
		st.ConfigPath = path
	}

	// Track occupied aliases (case-insensitive) starting from built-in commands.
	usedAliases := make(map[string]string) // lower(alias) -> owner command name
	builtinByLower := make(map[string]registry.CommandSpec)
	for _, b := range registry.BuiltinCommands {
		lower := strings.ToLower(b.Name)
		builtinByLower[lower] = b
		if b.CamelAlias != "" {
			usedAliases[strings.ToLower(b.CamelAlias)] = b.Name
		}
	}

	if path != "" {
		cfg, found, loadErr := LoadFile(path)
		st.ConfigFound = found
		if loadErr != nil {
			st.Diagnostics = append(st.Diagnostics, Diagnostic{
				Severity: SeverityError,
				Message:  i18n.Tf("Failed to parse %s: %v", "解析 %s 失败：%v", path, loadErr),
			})
		} else if found {
			// Sort keys for deterministic conflict resolution and display order.
			names := make([]string, 0, len(cfg.Commands))
			for name := range cfg.Commands {
				names = append(names, name)
			}
			sort.Strings(names)

			for _, rawName := range names {
				cmdCfg := cfg.Commands[rawName]
				name := strings.TrimSpace(rawName)
				lower := strings.ToLower(name)

				if !validCmdNameRe.MatchString(name) {
					st.Diagnostics = append(st.Diagnostics, Diagnostic{
						Severity: SeverityError,
						Name:     rawName,
						Message:  i18n.Tf("Invalid command name %q (must match ^[a-zA-Z][a-zA-Z0-9_-]*$).", "非法命令名 %q（必须匹配 ^[a-zA-Z][a-zA-Z0-9_-]*$）。", rawName),
					})
					continue
				}

				if registry.ReservedMetaNames[lower] {
					st.Diagnostics = append(st.Diagnostics, Diagnostic{
						Severity: SeverityError,
						Name:     name,
						Message:  i18n.Tf("Command %q is a protected meta-command and cannot be overridden.", "命令 %q 为受保护元命令，禁止覆盖。", name),
					})
					continue
				}

				if _, dup := st.Commands[lower]; dup {
					st.Diagnostics = append(st.Diagnostics, Diagnostic{
						Severity: SeverityError,
						Name:     name,
						Message:  i18n.Tf("Duplicate custom command name %q (case-insensitive collision).", "自定义命令名 %q 重复（大小写不敏感冲突）。", name),
					})
					continue
				}

				if err := validateExecutionBody(cmdCfg); err != nil {
					st.Diagnostics = append(st.Diagnostics, Diagnostic{
						Severity: SeverityError,
						Name:     name,
						Message:  err.Error(),
					})
					continue
				}

				builtinSpec, isBuiltin := builtinByLower[lower]
				source := registry.SourceCustom
				if isBuiltin {
					if !cmdCfg.Override {
						st.Diagnostics = append(st.Diagnostics, Diagnostic{
							Severity: SeverityError,
							Name:     name,
							Message:  i18n.Tf("Command %q conflicts with built-in command; set \"override\": true to replace it explicitly.", "命令 %q 与内置命令重名；如需覆盖请显式设置 \"override\": true。", name),
						})
						continue
					}
					source = registry.SourceOverride
				}

				alias, aliasDiag := resolveAlias(name, cmdCfg.Alias, isBuiltin, builtinSpec.CamelAlias, usedAliases)
				if aliasDiag != nil {
					st.Diagnostics = append(st.Diagnostics, *aliasDiag)
				}
				if alias != "" {
					usedAliases[strings.ToLower(alias)] = name
				}

				spec := buildCommandSpec(name, alias, source, cmdCfg, builtinSpec, isBuiltin)
				st.Commands[lower] = ResolvedCommand{
					Name:   name,
					Config: cmdCfg,
					Spec:   spec,
				}
				st.Specs = append(st.Specs, spec)
			}
		}
	}

	// Phase 2: Discover PATH / GKIT_PLUGIN_DIR external plugins (`gkit-<name>`).
	plugins, pluginDiags := discoverPlugins(builtinByLower, st.Commands, usedAliases)
	st.Diagnostics = append(st.Diagnostics, pluginDiags...)
	for _, p := range plugins {
		st.Plugins[strings.ToLower(p.Name)] = p
		st.Specs = append(st.Specs, p.Spec)
	}

	return st
}

func validateExecutionBody(cfg CommandConfig) error {
	modes := 0
	if len(cfg.Exec) > 0 {
		modes++
		if strings.TrimSpace(cfg.Exec[0]) == "" {
			return fmt.Errorf("%s", i18n.T("exec[0] cannot be empty.", "exec[0] 不能为空。"))
		}
	}
	if len(cfg.Steps) > 0 {
		modes++
		for i, step := range cfg.Steps {
			if len(step) == 0 || strings.TrimSpace(step[0]) == "" {
				return fmt.Errorf("%s", i18n.Tf("steps[%d] cannot be empty.", "steps[%d] 不能为空。", i))
			}
		}
	}
	if strings.TrimSpace(cfg.Shell) != "" {
		modes++
	}
	if modes == 0 {
		return fmt.Errorf("%s", i18n.T("Must specify one of \"exec\", \"steps\", or \"shell\".", "必须指定 \"exec\"、\"steps\" 或 \"shell\" 之一。"))
	}
	if modes > 1 {
		return fmt.Errorf("%s", i18n.T("Specify only one of \"exec\", \"steps\", or \"shell\".", "\"exec\"、\"steps\" 与 \"shell\" 只能三选一。"))
	}
	return nil
}

// deriveCamelAlias turns "sync" -> "gSync", "tag-rc" -> "gTagRc".
func deriveCamelAlias(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool {
		return r == '-' || r == '_'
	})
	var b strings.Builder
	b.WriteByte('g')
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		if len(p) > 1 {
			b.WriteString(strings.ToLower(p[1:]))
		}
	}
	return b.String()
}

func resolveAlias(cmdName, requested string, isBuiltin bool, builtinAlias string, usedAliases map[string]string) (string, *Diagnostic) {
	req := strings.TrimSpace(requested)
	if req == "-" || strings.EqualFold(req, "none") {
		return "", nil
	}

	// If overriding a built-in command with no explicit alias, preserve built-in alias.
	if req == "" && isBuiltin {
		return builtinAlias, nil
	}

	explicit := req != ""
	candidate := req
	if !explicit {
		candidate = deriveCamelAlias(cmdName)
	}

	if !validAliasNameRe.MatchString(candidate) {
		return "", &Diagnostic{
			Severity: SeverityWarning,
			Name:     cmdName,
			Message:  i18n.Tf("Ignored invalid alias %q for %q (must match ^[a-zA-Z][a-zA-Z0-9_]*$).", "已忽略命令 %q 的非法别名 %q（必须匹配 ^[a-zA-Z][a-zA-Z0-9_]*$）。", candidate, cmdName),
		}
	}

	lower := strings.ToLower(candidate)
	if registry.SystemReservedAliases[lower] {
		return "", &Diagnostic{
			Severity: SeverityWarning,
			Name:     cmdName,
			Message:  i18n.Tf("Skipped alias %q for %q because it collides with a common system/shell command (invoke via `gkit %s` or `gk %s`).", "已跳过命令 %q 的别名 %q，避免与系统/Shell 常用命令冲突（仍可使用 `gkit %s` 或 `gk %s`）。", candidate, cmdName, cmdName, cmdName),
		}
	}

	if owner, exists := usedAliases[lower]; exists && !strings.EqualFold(owner, cmdName) {
		return "", &Diagnostic{
			Severity: SeverityWarning,
			Name:     cmdName,
			Message:  i18n.Tf("Skipped alias %q for %q because it collides with existing command %q (case-insensitive).", "已跳过命令 %q 的别名 %q，因与已有命令 %q 冲突（大小写不敏感）。", candidate, cmdName, owner),
		}
	}

	return candidate, nil
}

func buildCommandSpec(name, alias string, source registry.CommandSource, cfg CommandConfig, builtin registry.CommandSpec, isBuiltin bool) registry.CommandSpec {
	category := registry.CategoryCustom
	if isBuiltin {
		category = builtin.Category
	}

	summary := strings.TrimSpace(cfg.Summary)
	summaryZH := strings.TrimSpace(cfg.SummaryZH)
	if summary == "" && summaryZH != "" {
		summary = summaryZH
	}
	if summary == "" {
		if isBuiltin {
			summary = builtin.Summary
		} else {
			summary = "User-defined custom command"
		}
	}
	if summaryZH == "" {
		if isBuiltin {
			summaryZH = builtin.SummaryZH
		} else if cfg.Summary != "" {
			summaryZH = cfg.Summary
		} else {
			summaryZH = "用户自定义命令"
		}
	}

	usage := strings.TrimSpace(cfg.Usage)
	if usage == "" {
		if isBuiltin {
			usage = builtin.Usage
		} else {
			usage = fmt.Sprintf("gkit %s [args...]", name)
		}
	}

	example := strings.TrimSpace(cfg.Example)
	if example == "" {
		if isBuiltin {
			example = builtin.Example
		} else {
			example = fmt.Sprintf("gkit %s", name)
		}
	}

	var routing, routingZH string
	switch {
	case len(cfg.Exec) > 0:
		routing = fmt.Sprintf("Runs `%s` with extra arguments appended.", strings.Join(cfg.Exec, " "))
		routingZH = fmt.Sprintf("执行 `%s`，附加参数自动追加到末尾。", strings.Join(cfg.Exec, " "))
	case len(cfg.Steps) > 0:
		routing = fmt.Sprintf("Runs %d sequential steps; extra arguments append to the last step.", len(cfg.Steps))
		routingZH = fmt.Sprintf("按顺序执行 %d 个步骤，附加参数追加到最后一步。", len(cfg.Steps))
	case strings.TrimSpace(cfg.Shell) != "":
		routing = fmt.Sprintf("Runs shell command `%s`.", strings.TrimSpace(cfg.Shell))
		routingZH = fmt.Sprintf("执行 Shell 命令 `%s`。", strings.TrimSpace(cfg.Shell))
	}

	completeBranches := cfg.CompleteBranches
	if isBuiltin && !completeBranches {
		completeBranches = builtin.CompleteBranches
	}

	return registry.CommandSpec{
		Name:             name,
		CamelAlias:       alias,
		Category:         category,
		Usage:            usage,
		Summary:          summary,
		SummaryZH:        summaryZH,
		ArgRouting:       routing,
		ArgRoutingZH:     routingZH,
		Example:          example,
		CompleteBranches: completeBranches,
		Source:           source,
	}
}
