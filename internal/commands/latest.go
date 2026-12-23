package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/haoyinag/gkit/internal/gitx"
	"github.com/haoyinag/gkit/internal/i18n"
)

// repoConfig represents optional repository-level `.gkit.json` settings.
type repoConfig struct {
	Latest latestRepoConfig `json:"latest"`
}

type latestRepoConfig struct {
	Patterns []string `json:"patterns"`
	Exclude  []string `json:"exclude"`
	Remote   string   `json:"remote"`
	Sort     string   `json:"sort"`
	Limit    int      `json:"limit"`
}

// ParsedVersion holds structured components for natural/SemVer comparison.
type ParsedVersion struct {
	Valid     bool
	Nums      []int
	PreRank   int // -3=alpha, -2=beta, -1=rc/pre, 0=stable, 1=hotfix/sp/patch
	PreNum    int
	RawSuffix string
}

// LatestCandidate represents a matched version branch with sorting and display metadata.
type LatestCandidate struct {
	Name          string
	Track         string // e.g. "release", "dev", "root"
	Version       ParsedVersion
	InLocal       bool
	InRemote      bool
	CommitterUnix int64
	RelDate       string
	Subject       string
}

var defaultLatestPatterns = []string{
	"release/{ver}",
	"releases/{ver}",
	"rel/{ver}",
	"dev/{ver}",
	"version/{ver}",
	"{ver}",
}

var defaultLatestExcludes = []string{
	"feature/*",
	"feat/*",
	"bugfix/*",
	"fix/*",
	"hotfix/*",
	"backup/*",
	"diagnose/*",
	"chore/*",
	"archive/*",
	"docs/*",
	"test/*",
	"ci/*",
}

// LatestOptions configures `gkit latest` discovery.
type LatestOptions struct {
	Prefix   string
	Quiet    bool
	Local    bool
	Fetch    bool
	SortBy   string // "semver" or "time"
	Limit    int    // 0 means all
	Patterns []string
	Exclude  []string
	Remote   string
}

// Latest implements `gkit latest [prefix] [-q|--name] [-n N|--all] [--local] [--fetch] [--by semver|time] [--pattern P] [--remote R]`.
func Latest(ctx *Context, args []string) int {
	if !ctx.Git.IsWorkTree() {
		ctx.UI.Error("%s", i18n.T("gkit latest must be run inside a Git working tree.", "gkit latest 必须在 Git 仓库目录内运行。"))
		return 1
	}

	opts := LatestOptions{
		SortBy: "semver",
		Limit:  5,
		Remote: "origin",
	}

	// Load repository `.gkit.json` and git config defaults before CLI flags.
	cfg := loadRepoLatestConfig(ctx)
	if len(cfg.Patterns) > 0 {
		opts.Patterns = append([]string(nil), cfg.Patterns...)
	}
	if len(cfg.Exclude) > 0 {
		opts.Exclude = append([]string(nil), cfg.Exclude...)
	}
	if strings.TrimSpace(cfg.Remote) != "" {
		opts.Remote = strings.TrimSpace(cfg.Remote)
	}
	if strings.EqualFold(cfg.Sort, "time") || strings.EqualFold(cfg.Sort, "semver") {
		opts.SortBy = strings.ToLower(cfg.Sort)
	}
	if cfg.Limit > 0 {
		opts.Limit = cfg.Limit
	}

	if v, err := ctx.Git.ConfigGet("gkit.latest.remote"); err == nil && strings.TrimSpace(v) != "" {
		opts.Remote = strings.TrimSpace(v)
	}
	if v, err := ctx.Git.ConfigGet("gkit.latest.pattern"); err == nil && strings.TrimSpace(v) != "" {
		opts.Patterns = splitCSV(v)
	}

	var cliPatterns []string
	limitSet := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-q" || arg == "--name" || arg == "--quiet":
			opts.Quiet = true
		case arg == "--local" || arg == "--offline":
			opts.Local = true
		case arg == "--fetch":
			opts.Fetch = true
		case arg == "--all":
			opts.Limit = 0
			limitSet = true
		case arg == "-n" || arg == "--limit":
			if i+1 >= len(args) {
				ctx.UI.Error("%s", i18n.T("Missing value for --limit/-n.", "缺少 --limit/-n 的参数值。"))
				return 1
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 0 {
				ctx.UI.Error("%s", i18n.Tf("Invalid limit %q; expected a non-negative integer.", "无效的条数限制 %q，应为非负整数。", args[i]))
				return 1
			}
			opts.Limit = n
			limitSet = true
		case strings.HasPrefix(arg, "--limit="):
			raw := strings.TrimPrefix(arg, "--limit=")
			n, err := strconv.Atoi(raw)
			if err != nil || n < 0 {
				ctx.UI.Error("%s", i18n.Tf("Invalid limit %q; expected a non-negative integer.", "无效的条数限制 %q，应为非负整数。", raw))
				return 1
			}
			opts.Limit = n
			limitSet = true
		case arg == "--by":
			if i+1 >= len(args) {
				ctx.UI.Error("%s", i18n.T("Missing value for --by (semver or time).", "缺少 --by 参数值（semver 或 time）。"))
				return 1
			}
			i++
			v := strings.ToLower(strings.TrimSpace(args[i]))
			if v != "semver" && v != "time" {
				ctx.UI.Error("%s", i18n.Tf("Invalid --by value %q (use semver or time).", "无效的 --by 值 %q（仅支持 semver 或 time）。", args[i]))
				return 1
			}
			opts.SortBy = v
		case strings.HasPrefix(arg, "--by="):
			v := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(arg, "--by=")))
			if v != "semver" && v != "time" {
				ctx.UI.Error("%s", i18n.Tf("Invalid --by value %q (use semver or time).", "无效的 --by 值 %q（仅支持 semver 或 time）。", v))
				return 1
			}
			opts.SortBy = v
		case arg == "--pattern":
			if i+1 >= len(args) {
				ctx.UI.Error("%s", i18n.T("Missing value for --pattern.", "缺少 --pattern 参数值。"))
				return 1
			}
			i++
			cliPatterns = append(cliPatterns, splitCSV(args[i])...)
		case strings.HasPrefix(arg, "--pattern="):
			cliPatterns = append(cliPatterns, splitCSV(strings.TrimPrefix(arg, "--pattern="))...)
		case arg == "--remote":
			if i+1 >= len(args) {
				ctx.UI.Error("%s", i18n.T("Missing value for --remote.", "缺少 --remote 参数值。"))
				return 1
			}
			i++
			opts.Remote = strings.TrimSpace(args[i])
		case strings.HasPrefix(arg, "--remote="):
			opts.Remote = strings.TrimSpace(strings.TrimPrefix(arg, "--remote="))
		case strings.HasPrefix(arg, "-"):
			ctx.UI.Error("%s", i18n.Tf("Unknown flag %q for latest.", "latest 不支持参数 %q。", arg))
			return 1
		default:
			if opts.Prefix == "" {
				opts.Prefix = strings.Trim(strings.TrimSpace(arg), "/")
			} else {
				ctx.UI.Error("%s", i18n.Tf("Unexpected argument %q for latest.", "latest 存在多余参数 %q。", arg))
				return 1
			}
		}
	}

	if len(cliPatterns) > 0 {
		opts.Patterns = cliPatterns
	}
	if !limitSet && opts.Limit <= 0 {
		opts.Limit = 5
	}

	candidates, usedRemote, err := DiscoverLatestBranches(ctx, opts)
	if err != nil {
		ctx.UI.Error("%s", err.Error())
		return gitx.ExitCode(err)
	}
	if len(candidates) == 0 {
		if opts.Prefix != "" {
			ctx.UI.Error("%s", i18n.Tf("No version branches matched under prefix %q.", "在前缀 %q 下未找到匹配的版本分支。", opts.Prefix))
		} else {
			ctx.UI.Error("%s", i18n.T("No version branches matched. Use --pattern or add .gkit.json to customize matching.", "未找到匹配的版本分支。可使用 --pattern 或在仓库根目录添加 .gkit.json 自定义规则。"))
		}
		return 1
	}

	if opts.Quiet {
		fmt.Fprintln(ctx.UI.Out, candidates[0].Name)
		return 0
	}

	renderLatestList(ctx, candidates, opts, usedRemote)
	return 0
}

// ResolveLatestRef expands `@latest` or `@latest:<prefix>` into the highest-ranked version branch name.
// If token does not start with `@latest`, it returns (token, false, nil).
func ResolveLatestRef(ctx *Context, token string, offline bool) (string, bool, error) {
	trimmed := strings.TrimSpace(token)
	lower := strings.ToLower(trimmed)
	if lower != "@latest" && !strings.HasPrefix(lower, "@latest:") {
		return token, false, nil
	}

	prefix := ""
	if strings.HasPrefix(lower, "@latest:") {
		prefix = strings.Trim(strings.TrimSpace(trimmed[len("@latest:"):]), "/")
	}

	opts := LatestOptions{
		Prefix: prefix,
		Local:  offline,
		SortBy: "semver",
		Limit:  1,
		Remote: "origin",
	}
	cfg := loadRepoLatestConfig(ctx)
	if len(cfg.Patterns) > 0 {
		opts.Patterns = cfg.Patterns
	}
	if len(cfg.Exclude) > 0 {
		opts.Exclude = cfg.Exclude
	}
	if strings.TrimSpace(cfg.Remote) != "" {
		opts.Remote = strings.TrimSpace(cfg.Remote)
	}
	if v, err := ctx.Git.ConfigGet("gkit.latest.remote"); err == nil && strings.TrimSpace(v) != "" {
		opts.Remote = strings.TrimSpace(v)
	}
	if v, err := ctx.Git.ConfigGet("gkit.latest.pattern"); err == nil && strings.TrimSpace(v) != "" {
		opts.Patterns = splitCSV(v)
	}

	candidates, _, err := DiscoverLatestBranches(ctx, opts)
	if err != nil {
		return "", true, err
	}
	if len(candidates) == 0 {
		if prefix != "" {
			return "", true, fmt.Errorf("%s", i18n.Tf("no version branches matched for @latest:%s", "未找到匹配 @latest:%s 的版本分支", prefix))
		}
		return "", true, fmt.Errorf("%s", i18n.T("no version branches matched for @latest", "未找到匹配 @latest 的版本分支"))
	}
	return candidates[0].Name, true, nil
}

// DiscoverLatestBranches gathers, filters, and sorts version branches according to opts.
func DiscoverLatestBranches(ctx *Context, opts LatestOptions) ([]LatestCandidate, bool, error) {
	remote := strings.TrimSpace(opts.Remote)
	if remote == "" {
		remote = "origin"
	}

	hasRemote := ctx.Git.HasRemote(remote)
	if opts.Fetch && hasRemote && !opts.Local {
		if code := ctx.RunStepNoInput(i18n.Tf("Fetch %s updates", "拉取 %s 最新引用", remote), "fetch", remote, "--prune"); code != 0 {
			return nil, false, &gitx.ExitError{Code: code, Err: fmt.Errorf("git fetch %s failed", remote)}
		}
	}

	localMetas, _ := ctx.Git.RefMetas("refs/heads/", 2)
	remoteCachedMetas, _ := ctx.Git.RefMetas("refs/remotes/"+remote+"/", 3)

	// Collect candidate names and track local/remote presence.
	seen := make(map[string]*LatestCandidate)
	ensure := func(name string) *LatestCandidate {
		c, ok := seen[name]
		if !ok {
			c = &LatestCandidate{Name: name}
			seen[name] = c
		}
		return c
	}

	for name, meta := range localMetas {
		c := ensure(name)
		c.InLocal = true
		if meta.CommitterUnix > c.CommitterUnix {
			c.CommitterUnix = meta.CommitterUnix
			c.RelDate = meta.RelDate
			c.Subject = meta.Subject
		}
	}

	usedRemote := false
	if !opts.Local && hasRemote {
		remoteBranches, err := ctx.Git.RemoteBranches(remote)
		if err == nil {
			usedRemote = true
			for _, name := range remoteBranches {
				c := ensure(name)
				c.InRemote = true
				if meta, ok := remoteCachedMetas[name]; ok && meta.CommitterUnix > c.CommitterUnix {
					c.CommitterUnix = meta.CommitterUnix
					c.RelDate = meta.RelDate
					c.Subject = meta.Subject
				}
			}
		} else {
			if !opts.Quiet {
				ctx.UI.Warn("%s", i18n.Tf("Failed to query remote %q; falling back to local refs.", "查询远端 %q 失败，已降级为本地引用。", remote))
			}
		}
	}

	if !usedRemote {
		for name, meta := range remoteCachedMetas {
			c := ensure(name)
			c.InRemote = true
			if meta.CommitterUnix > c.CommitterUnix {
				c.CommitterUnix = meta.CommitterUnix
				c.RelDate = meta.RelDate
				c.Subject = meta.Subject
			}
		}
	}

	patterns := opts.Patterns
	if len(patterns) == 0 {
		patterns = defaultLatestPatterns
	}
	excludes := defaultLatestExcludes
	if len(opts.Exclude) > 0 {
		excludes = append(append([]string(nil), defaultLatestExcludes...), opts.Exclude...)
	}

	prefixFilter := strings.ToLower(strings.Trim(opts.Prefix, "/"))
	matched := make([]LatestCandidate, 0, len(seen))
	for _, c := range seen {
		if isExcludedBranch(c.Name, excludes) {
			continue
		}
		ver, ok := matchVersionBranch(c.Name, patterns)
		if !ok {
			continue
		}
		track := branchTrack(c.Name)
		if prefixFilter != "" {
			nameLower := strings.ToLower(c.Name)
			if strings.ToLower(track) != prefixFilter && !strings.HasPrefix(nameLower, prefixFilter+"/") {
				continue
			}
		}
		c.Track = track
		c.Version = ver
		matched = append(matched, *c)
	}

	sortLatestCandidates(matched, opts.SortBy)
	return matched, usedRemote, nil
}

func renderLatestList(ctx *Context, candidates []LatestCandidate, opts LatestOptions, usedRemote bool) {
	total := len(candidates)
	limit := opts.Limit
	if limit <= 0 || limit > total {
		limit = total
	}
	shown := candidates[:limit]

	// Determine most recently active branch among all matched candidates with known timestamps.
	activeIdx := -1
	var maxTS int64
	for i, c := range candidates {
		if c.CommitterUnix > maxTS {
			maxTS = c.CommitterUnix
			activeIdx = i
		}
	}
	activeName := ""
	if activeIdx >= 0 && maxTS > 0 {
		activeName = candidates[activeIdx].Name
	}

	// Track first occurrence per track (e.g. release vs dev) when multiple tracks exist.
	trackLatest := make(map[string]string)
	for _, c := range candidates {
		if _, exists := trackLatest[c.Track]; !exists {
			trackLatest[c.Track] = c.Name
		}
	}

	paint := func(ansi, text string) string {
		if ctx.UI.ColorOut {
			return ansi + text + "\x1b[0m"
		}
		return text
	}

	sourceLabel := i18n.T("local refs", "本地引用")
	if usedRemote {
		sourceLabel = fmt.Sprintf("remote %s", opts.Remote)
		if i18n.IsZH() {
			sourceLabel = fmt.Sprintf("远端 %s 实时", opts.Remote)
		}
	}
	header := i18n.Tf(
		"Latest version branches (showing %d/%d, sort: %s, source: %s)",
		"最新版本分支（显示 %d/%d，排序：%s，来源：%s）",
		len(shown), total, opts.SortBy, sourceLabel,
	)
	if opts.Prefix != "" {
		header += fmt.Sprintf(" [%s]", opts.Prefix)
	}
	fmt.Fprintln(ctx.UI.Out, paint("\x1b[1;36m", header))

	maxNameWidth := 0
	for _, c := range shown {
		if len(c.Name) > maxNameWidth {
			maxNameWidth = len(c.Name)
		}
	}
	if maxNameWidth < 14 {
		maxNameWidth = 14
	}

	for i, c := range shown {
		var badges []string
		if i == 0 {
			badges = append(badges, paint("\x1b[1;32m", i18n.T("★ latest", "★ 最新版本")))
		} else if len(trackLatest) > 1 && trackLatest[c.Track] == c.Name && c.Track != "root" {
			badges = append(badges, paint("\x1b[36m", i18n.Tf("● %s latest", "● %s 线最新", c.Track)))
		}
		if activeName != "" && c.Name == activeName && i != 0 {
			badges = append(badges, paint("\x1b[33m", i18n.T("⚡ most active", "⚡ 最近活跃")))
		}

		loc := "[local]"
		if c.InLocal && c.InRemote {
			loc = "[local+remote]"
		} else if c.InRemote {
			loc = "[remote]"
		}

		metaParts := []string{paint("\x1b[90m", loc)}
		if c.RelDate != "" {
			metaParts = append(metaParts, paint("\x1b[90m", "("+c.RelDate+")"))
		}
		if c.Subject != "" {
			subj := c.Subject
			if r := []rune(subj); len(r) > 46 {
				subj = string(r[:43]) + "..."
			}
			metaParts = append(metaParts, subj)
		}

		namePad := c.Name + strings.Repeat(" ", maxNameWidth-len(c.Name))
		if i == 0 {
			namePad = paint("\x1b[1;32m", namePad)
		} else {
			namePad = paint("\x1b[1m", namePad)
		}

		line := fmt.Sprintf("  %2d. %s  %s", i+1, namePad, strings.Join(metaParts, " "))
		if len(badges) > 0 {
			line += "  " + strings.Join(badges, " ")
		}
		fmt.Fprintln(ctx.UI.Out, line)
	}

	if activeName != "" && activeName != candidates[0].Name && opts.SortBy == "semver" {
		fmt.Fprintf(ctx.UI.Out, "%s\n", paint("\x1b[33m", i18n.Tf(
			"Note: most recently committed branch is %s (%s), which differs from highest version %s.",
			"提示：最近提交的分支为 %s（%s），与最高版本 %s 不同，请确认所需基线。",
			activeName, candidates[activeIdx].RelDate, candidates[0].Name,
		)))
	}
}

func loadRepoLatestConfig(ctx *Context) latestRepoConfig {
	root, err := ctx.Git.TopLevel()
	if err != nil || strings.TrimSpace(root) == "" {
		return latestRepoConfig{}
	}
	cfgPath := filepath.Join(root, ".gkit.json")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return latestRepoConfig{}
	}
	// Strip UTF-8 BOM if present.
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	var cfg repoConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		ctx.UI.Warn("%s", i18n.Tf("Failed to parse %s: %v (using default latest rules).", "解析 %s 失败：%v（已使用默认规则）。", cfgPath, err))
		return latestRepoConfig{}
	}
	return cfg.Latest
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func branchTrack(name string) string {
	if idx := strings.IndexByte(name, '/'); idx > 0 {
		return name[:idx]
	}
	return "root"
}

func isExcludedBranch(name string, excludes []string) bool {
	lower := strings.ToLower(name)
	for _, pattern := range excludes {
		p := strings.ToLower(strings.TrimSpace(pattern))
		if p == "" {
			continue
		}
		if strings.HasSuffix(p, "/*") {
			prefix := strings.TrimSuffix(p, "*")
			if strings.HasPrefix(lower, prefix) {
				return true
			}
			continue
		}
		if ok, _ := path.Match(p, lower); ok {
			return true
		}
	}
	return false
}

// matchVersionBranch checks if branch matches any pattern.
// Patterns support `{ver}` as a strict version segment placeholder (e.g. `dev/{ver}`, `dev/{ver}/stable`)
// as well as standard path globs (e.g. `release/*`).
func matchVersionBranch(branch string, patterns []string) (ParsedVersion, bool) {
	bSegs := strings.Split(branch, "/")
	for _, rawPattern := range patterns {
		pat := strings.Trim(strings.TrimSpace(rawPattern), "/")
		if pat == "" {
			continue
		}
		if strings.Contains(pat, "{ver}") {
			pSegs := strings.Split(pat, "/")
			if len(pSegs) != len(bSegs) {
				continue
			}
			matchedAll := true
			var parsed ParsedVersion
			for i := range pSegs {
				if pSegs[i] == "{ver}" {
					v := ParseVersionSegment(bSegs[i])
					if !v.Valid {
						matchedAll = false
						break
					}
					// For root-level `{ver}` (single-segment branch), require leading 'v'/'V' or a dotted version
					// so arbitrary numeric branch names like "123" aren't accidentally treated as version branches.
					if len(pSegs) == 1 && !hasRootVersionSignal(bSegs[i]) {
						matchedAll = false
						break
					}
					parsed = v
				} else {
					ok, err := path.Match(strings.ToLower(pSegs[i]), strings.ToLower(bSegs[i]))
					if err != nil || !ok {
						matchedAll = false
						break
					}
				}
			}
			if matchedAll {
				return parsed, true
			}
			continue
		}

		// Standard glob pattern (e.g. "release/*" or "rel-*"): match segment count and glob.
		pSegs := strings.Split(pat, "/")
		if len(pSegs) != len(bSegs) {
			continue
		}
		matchedAll := true
		for i := range pSegs {
			ok, err := path.Match(strings.ToLower(pSegs[i]), strings.ToLower(bSegs[i]))
			if err != nil || !ok {
				matchedAll = false
				break
			}
		}
		if !matchedAll {
			continue
		}
		// Extract version from the last matching segment if possible.
		v := ParseVersionSegment(bSegs[len(bSegs)-1])
		return v, true
	}
	return ParsedVersion{}, false
}

func hasRootVersionSignal(seg string) bool {
	if len(seg) >= 2 && (seg[0] == 'v' || seg[0] == 'V') && seg[1] >= '0' && seg[1] <= '9' {
		return true
	}
	return strings.Contains(seg, ".")
}

// ParseVersionSegment parses a version token such as "v3.12.0", "2.2.8", "202604", "v3.5.0-rc.1", "v2.4.0-hotfix1".
func ParseVersionSegment(seg string) ParsedVersion {
	s := strings.TrimSpace(seg)
	if s == "" {
		return ParsedVersion{}
	}
	if len(s) >= 2 && (s[0] == 'v' || s[0] == 'V') && s[1] >= '0' && s[1] <= '9' {
		s = s[1:]
	}
	if s == "" || s[0] < '0' || s[0] > '9' {
		return ParsedVersion{}
	}

	// Split numeric prefix from optional qualifier suffix (alpha/beta/rc/pre/hotfix/sp/patch).
	var nums []int
	i := 0
	for i < len(s) {
		if s[i] < '0' || s[i] > '9' {
			break
		}
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		val, err := strconv.Atoi(s[start:i])
		if err != nil {
			return ParsedVersion{}
		}
		nums = append(nums, val)
		if i < len(s) && (s[i] == '.' || s[i] == '_' || s[i] == '-') {
			// Peek whether the next char starts another numeric segment.
			if i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
				i++
				continue
			}
			// Otherwise break so the remainder is parsed as a qualifier suffix.
			i++
			break
		}
	}

	if len(nums) == 0 {
		return ParsedVersion{}
	}

	preRank := 0
	preNum := 0
	suffix := strings.ToLower(strings.TrimSpace(s[i:]))
	if suffix != "" {
		rank, num, ok := parseVersionQualifier(suffix)
		if !ok {
			return ParsedVersion{}
		}
		preRank = rank
		preNum = num
	}

	return ParsedVersion{
		Valid:     true,
		Nums:      nums,
		PreRank:   preRank,
		PreNum:    preNum,
		RawSuffix: suffix,
	}
}

func parseVersionQualifier(q string) (rank int, num int, ok bool) {
	prefixes := []struct {
		key  string
		rank int
	}{
		{"alpha", -3},
		{"beta", -2},
		{"preview", -1},
		{"pre", -1},
		{"rc", -1},
		{"hotfix", 1},
		{"patch", 1},
		{"sp", 1},
	}
	for _, p := range prefixes {
		if strings.HasPrefix(q, p.key) {
			rest := strings.TrimPrefix(q, p.key)
			rest = strings.TrimLeft(rest, "._-")
			if rest == "" {
				return p.rank, 0, true
			}
			n, err := strconv.Atoi(rest)
			if err != nil {
				return 0, 0, false
			}
			return p.rank, n, true
		}
	}
	return 0, 0, false
}

// CompareVersion compares a and b; returns >0 if a > b, <0 if a < b, 0 if equal.
func CompareVersion(a, b ParsedVersion) int {
	if a.Valid != b.Valid {
		if a.Valid {
			return 1
		}
		return -1
	}
	if !a.Valid && !b.Valid {
		return 0
	}
	maxLen := len(a.Nums)
	if len(b.Nums) > maxLen {
		maxLen = len(b.Nums)
	}
	for i := 0; i < maxLen; i++ {
		va, vb := 0, 0
		if i < len(a.Nums) {
			va = a.Nums[i]
		}
		if i < len(b.Nums) {
			vb = b.Nums[i]
		}
		if va != vb {
			if va > vb {
				return 1
			}
			return -1
		}
	}
	if a.PreRank != b.PreRank {
		if a.PreRank > b.PreRank {
			return 1
		}
		return -1
	}
	if a.PreNum != b.PreNum {
		if a.PreNum > b.PreNum {
			return 1
		}
		return -1
	}
	return 0
}

func sortLatestCandidates(candidates []LatestCandidate, sortBy string) {
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if sortBy == "time" {
			if a.CommitterUnix != b.CommitterUnix {
				return a.CommitterUnix > b.CommitterUnix
			}
		}
		if cmp := CompareVersion(a.Version, b.Version); cmp != 0 {
			return cmp > 0
		}
		if a.CommitterUnix != b.CommitterUnix {
			return a.CommitterUnix > b.CommitterUnix
		}
		return a.Name > b.Name
	})
}
