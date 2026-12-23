package commands

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/haoyinag/gkit/internal/i18n"
)

const (
	defaultUpgradeRepo = "haoyinag/gkit"
	upgradeHTTPTimeout = 45 * time.Second
)

// InstallSource classifies how the currently running gkit binary was installed.
type InstallSource string

const (
	InstallSourceStandalone InstallSource = "standalone"
	InstallSourceHomebrew   InstallSource = "homebrew"
	InstallSourceScoop      InstallSource = "scoop"
	InstallSourceWinget     InstallSource = "winget"
)

// DetectInstallSource inspects the executable path (and its symlink target) to identify
// whether gkit is managed by a package manager.
func DetectInstallSource(exePath string) InstallSource {
	candidates := []string{exePath}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil && resolved != "" && resolved != exePath {
		candidates = append(candidates, resolved)
	}
	for _, p := range candidates {
		norm := strings.ToLower(filepath.ToSlash(filepath.Clean(p)))
		switch {
		case strings.Contains(norm, "/cellar/gkit/") || strings.Contains(norm, "/homebrew/") || strings.Contains(norm, "/linuxbrew/"):
			return InstallSourceHomebrew
		case strings.Contains(norm, "/scoop/apps/gkit/") || strings.Contains(norm, "/scoop/shims/"):
			return InstallSourceScoop
		case strings.Contains(norm, "/microsoft/winget/"):
			return InstallSourceWinget
		}
	}
	return InstallSourceStandalone
}

// PackageManagerUpgradeHint returns the recommended upgrade command for managed installations.
func PackageManagerUpgradeHint(src InstallSource) string {
	switch src {
	case InstallSourceHomebrew:
		return "brew upgrade gkit"
	case InstallSourceScoop:
		return "scoop update gkit"
	case InstallSourceWinget:
		return "winget upgrade haoyinag.gkit"
	default:
		return ""
	}
}

// CleanupStaleOldBinary removes leftover `gkit.exe.old` created by a previous Windows self-upgrade.
func CleanupStaleOldBinary() {
	if runtime.GOOS != "windows" {
		return
	}
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return
	}
	_ = os.Remove(exe + ".old")
}

// FindAllExecutablesInPATH scans PATH and returns all distinct gkit executable paths in lookup order.
func FindAllExecutablesInPATH() []string {
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		return nil
	}
	names := []string{"gkit"}
	if runtime.GOOS == "windows" {
		names = []string{"gkit.exe", "gkit.cmd", "gkit.bat"}
	}
	seen := make(map[string]bool)
	var found []string
	for _, dir := range filepath.SplitList(pathEnv) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		for _, name := range names {
			candidate := filepath.Join(dir, name)
			info, err := os.Stat(candidate)
			if err != nil || info.IsDir() {
				continue
			}
			if runtime.GOOS != "windows" && info.Mode()&0o111 == 0 {
				continue
			}
			key := filepath.Clean(candidate)
			if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
				key = strings.ToLower(key)
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			found = append(found, candidate)
		}
	}
	return found
}

// CompareSemver compares two semantic versions (with optional leading 'v').
// Returns -1 if a < b, 0 if a == b, 1 if a > b.
func CompareSemver(a, b string) int {
	pa := parseSimpleSemver(a)
	pb := parseSimpleSemver(b)
	for i := 0; i < 3; i++ {
		if pa.nums[i] < pb.nums[i] {
			return -1
		}
		if pa.nums[i] > pb.nums[i] {
			return 1
		}
	}
	// Stable release > pre-release for the same major.minor.patch.
	if pa.pre == "" && pb.pre != "" {
		return 1
	}
	if pa.pre != "" && pb.pre == "" {
		return -1
	}
	if pa.pre < pb.pre {
		return -1
	}
	if pa.pre > pb.pre {
		return 1
	}
	return 0
}

type simpleSemver struct {
	nums [3]int
	pre  string
}

func parseSimpleSemver(raw string) simpleSemver {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	var res simpleSemver
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		res.pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	for i := 0; i < 3 && i < len(parts); i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil {
			res.nums[i] = n
		}
	}
	return res
}

// Upgrade implements `gkit upgrade [--check] [--version vX.Y.Z] [--force]`.
func Upgrade(ctx *Context, args []string, currentVersion string) int {
	checkOnly := false
	force := false
	targetVersion := ""

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--check":
			checkOnly = true
		case "--force", "-f":
			force = true
		case "--version":
			if i+1 >= len(args) {
				ctx.UI.Error("%s", i18n.T("Missing value for --version.", "缺少 --version 参数值。"))
				return 1
			}
			i++
			targetVersion = strings.TrimSpace(args[i])
		default:
			if strings.HasPrefix(arg, "--version=") {
				targetVersion = strings.TrimSpace(strings.TrimPrefix(arg, "--version="))
			} else {
				ctx.UI.Error("%s", i18n.Tf("Unknown flag %q for upgrade.", "upgrade 未知参数 %q。", arg))
				return 1
			}
		}
	}

	exePath, err := os.Executable()
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Cannot determine current executable path: %v", "无法获取当前可执行文件路径：%v", err))
		return 1
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil && resolved != "" {
		exePath = resolved
	}

	source := DetectInstallSource(exePath)
	if source != InstallSourceStandalone && !checkOnly {
		hint := PackageManagerUpgradeHint(source)
		ctx.UI.Warn("%s", i18n.Tf("gkit appears to be managed by %s (%s).", "检测到当前 gkit 由 %s 托管安装（%s）。", string(source), exePath))
		ctx.UI.Info("%s", i18n.Tf("Please upgrade via your package manager to avoid breaking checksums:", "为避免破坏包管理器校验记录，请使用对应包管理器升级："))
		ctx.UI.Info("  %s", hint)
		ctx.UI.Info("%s", i18n.T("Then run `gkit setup --refresh` to update shell completions.", "升级后可运行 `gkit setup --refresh` 刷新 Shell 补全缓存。"))
		return 0
	}

	if strings.Contains(currentVersion, "-dev") && !checkOnly && !force {
		ctx.UI.Warn("%s", i18n.Tf("Current build is a development version (%s).", "当前为本地开发构建版本（%s）。", currentVersion))
		ctx.UI.Info("%s", i18n.T("Re-run with `gkit upgrade --force` if you want to overwrite it with a release binary.", "如确认用正式发版覆盖它，请运行 `gkit upgrade --force`。"))
		return 1
	}

	client := &http.Client{Timeout: upgradeHTTPTimeout}
	repo := strings.TrimSpace(os.Getenv("GKIT_UPGRADE_REPO"))
	if repo == "" {
		repo = defaultUpgradeRepo
	}
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("GKIT_UPGRADE_BASE_URL")), "/")

	tag := targetVersion
	if tag == "" {
		ctx.UI.Step("%s", i18n.T("Checking latest release...", "正在检查最新版本..."))
		tag, err = resolveLatestTag(client, repo, baseURL)
		if err != nil {
			ctx.UI.Error("%s", i18n.Tf("Failed to check latest release: %v", "检查最新版本失败：%v", err))
			ctx.UI.Info("%s", i18n.T("Check network/proxy settings (HTTP_PROXY/HTTPS_PROXY) or pass --version vX.Y.Z.", "请检查网络或代理设置（HTTP_PROXY/HTTPS_PROXY），或使用 --version vX.Y.Z 指定版本。"))
			return 1
		}
	}
	if !strings.HasPrefix(tag, "v") {
		tag = "v" + tag
	}
	verNoV := strings.TrimPrefix(tag, "v")

	cmp := CompareSemver(currentVersion, verNoV)
	if checkOnly {
		if cmp >= 0 && !strings.Contains(currentVersion, "-dev") {
			ctx.UI.OK("%s", i18n.Tf("gkit %s is already up to date (latest: %s).", "当前 gkit %s 已是最新版本（最新：%s）。", currentVersion, tag))
		} else {
			ctx.UI.Info("%s", i18n.Tf("Update available: %s -> %s", "发现新版本：%s -> %s", currentVersion, tag))
			if source != InstallSourceStandalone {
				ctx.UI.Info("%s %s", i18n.T("Upgrade via:", "升级命令："), PackageManagerUpgradeHint(source))
			} else {
				ctx.UI.Info("%s", i18n.T("Run `gkit upgrade` to install.", "运行 `gkit upgrade` 即可更新。"))
			}
			ctx.UI.Info("Release notes: https://github.com/%s/releases/tag/%s", repo, tag)
		}
		return 0
	}

	if cmp == 0 && !force {
		ctx.UI.OK("%s", i18n.Tf("gkit %s is already up to date.", "当前 gkit %s 已是最新版本。", currentVersion))
		return 0
	}
	if cmp > 0 && targetVersion == "" && !force {
		ctx.UI.OK("%s", i18n.Tf("Current version (%s) is newer than latest release (%s). Use --force to overwrite.", "当前版本（%s）高于最新发版（%s）；如需覆盖请加 --force。", currentVersion, tag))
		return 0
	}

	ext := "tar.gz"
	if runtime.GOOS == "windows" {
		ext = "zip"
	}
	assetName := fmt.Sprintf("gkit_%s_%s_%s.%s", verNoV, runtime.GOOS, runtime.GOARCH, ext)
	downloadBase := fmt.Sprintf("https://github.com/%s/releases/download/%s", repo, tag)
	if baseURL != "" {
		downloadBase = baseURL + "/download/" + tag
	}
	assetURL := downloadBase + "/" + assetName
	checksumURL := downloadBase + "/checksums.txt"

	// Verify destination directory is writable before downloading.
	if err := checkDirWritable(filepath.Dir(exePath)); err != nil {
		ctx.UI.Error("%s", i18n.Tf("No write permission in %s: %v", "目录 %s 无写入权限：%v", filepath.Dir(exePath), err))
		if runtime.GOOS != "windows" {
			ctx.UI.Info("%s", i18n.T("Try running with `sudo gkit upgrade`, or install to ~/.local/bin.", "请尝试 `sudo gkit upgrade`，或改用 ~/.local/bin 安装。"))
		}
		return 1
	}

	tmpDir, err := os.MkdirTemp("", "gkit-upgrade-*")
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to create temp directory: %v", "创建临时目录失败：%v", err))
		return 1
	}
	defer os.RemoveAll(tmpDir)

	ctx.UI.Step("%s", i18n.Tf("Downloading checksums.txt for %s...", "正在下载 %s 的校验文件 checksums.txt...", tag))
	expectedHash, err := fetchExpectedChecksum(client, checksumURL, assetName)
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to fetch/verify checksums.txt: %v", "获取或解析 checksums.txt 失败：%v", err))
		return 1
	}

	archivePath := filepath.Join(tmpDir, assetName)
	ctx.UI.Step("%s", i18n.Tf("Downloading %s...", "正在下载 %s...", assetName))
	actualHash, err := downloadFileWithSHA256(client, assetURL, archivePath)
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to download %s: %v", "下载 %s 失败：%v", assetName, err))
		return 1
	}
	if !strings.EqualFold(actualHash, expectedHash) {
		ctx.UI.Error("%s", i18n.Tf("SHA256 mismatch for %s (expected %s, got %s). Aborting upgrade.", "%s 的 SHA256 校验失败（期望 %s，实际 %s），已中止更新。", assetName, expectedHash, actualHash))
		return 1
	}
	ctx.UI.OK("%s", i18n.T("SHA256 checksum verified.", "SHA256 完整性校验通过。"))

	binName := "gkit"
	if runtime.GOOS == "windows" {
		binName = "gkit.exe"
	}
	extractedBin := filepath.Join(tmpDir, binName)
	if ext == "zip" {
		err = extractBinaryFromZip(archivePath, binName, extractedBin)
	} else {
		err = extractBinaryFromTarGz(archivePath, binName, extractedBin)
	}
	if err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to extract %s: %v", "解压提取 %s 失败：%v", binName, err))
		return 1
	}

	if err := atomicReplaceBinary(exePath, extractedBin); err != nil {
		ctx.UI.Error("%s", i18n.Tf("Failed to replace %s: %v", "替换 %s 失败：%v", exePath, err))
		return 1
	}

	ctx.UI.OK("%s", i18n.Tf("Upgraded gkit: %s -> %s (%s)", "gkit 更新完成：%s -> %s（%s）", currentVersion, tag, exePath))
	ctx.UI.Info("Release notes: https://github.com/%s/releases/tag/%s", repo, tag)

	// Invoke the newly installed binary to refresh all existing shell caches with new commands/completions.
	refreshCmd := exec.Command(exePath, "setup", "--refresh")
	refreshCmd.Stdout = ctx.UI.Out
	refreshCmd.Stderr = ctx.UI.Err
	if refreshErr := refreshCmd.Run(); refreshErr != nil {
		ctx.UI.Warn("%s", i18n.Tf("Could not auto-refresh shell cache (%v). Run `gkit setup --refresh` manually.", "自动刷新 Shell 缓存失败（%v），请手动运行 `gkit setup --refresh`。", refreshErr))
	}

	// Warn if another gkit copy exists on PATH.
	if all := FindAllExecutablesInPATH(); len(all) > 1 {
		ctx.UI.Warn("%s", i18n.Tf("Multiple gkit binaries detected on PATH (%s). Ensure %s comes first or remove duplicates.", "检测到 PATH 中存在多个 gkit 副本（%s），请确保 %s 排在最前或清理重复副本。", strings.Join(all, ", "), exePath))
	}

	return 0
}

func resolveLatestTag(client *http.Client, repo, baseURL string) (string, error) {
	if baseURL != "" {
		resp, err := client.Get(baseURL + "/latest")
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("HTTP %d from %s/latest", resp.StatusCode, baseURL)
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return "", err
		}
		tag := strings.TrimSpace(string(body))
		if tag == "" {
			return "", errors.New("empty version response")
		}
		return tag, nil
	}

	// Primary: follow-disabled GET to /releases/latest avoids unauthenticated GitHub API rate limits.
	noRedirectClient := &http.Client{
		Timeout: client.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("https://github.com/%s/releases/latest", repo), nil)
	if err == nil {
		req.Header.Set("User-Agent", "gkit-upgrader")
		if resp, err := noRedirectClient.Do(req); err == nil {
			_ = resp.Body.Close()
			if loc := resp.Header.Get("Location"); loc != "" {
				if idx := strings.LastIndex(loc, "/tag/"); idx >= 0 {
					tag := strings.TrimSpace(loc[idx+len("/tag/"):])
					if tag != "" {
						return tag, nil
					}
				}
			}
		}
	}

	// Fallback: GitHub Releases API.
	apiReq, err := http.NewRequest(http.MethodGet, fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo), nil)
	if err != nil {
		return "", err
	}
	apiReq.Header.Set("User-Agent", "gkit-upgrader")
	apiReq.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(apiReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}
	var payload struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&payload); err != nil {
		return "", err
	}
	if strings.TrimSpace(payload.TagName) == "" {
		return "", errors.New("empty tag_name in release response")
	}
	return strings.TrimSpace(payload.TagName), nil
}

func fetchExpectedChecksum(client *http.Client, url, assetName string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "gkit-upgrader")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	scanner := bufio.NewScanner(io.LimitReader(resp.Body, 256*1024))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && strings.TrimPrefix(fields[1], "*") == assetName {
			return strings.ToLower(fields[0]), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("checksum entry for %s not found in checksums.txt", assetName)
}

func downloadFileWithSHA256(client *http.Client, url, destPath string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "gkit-upgrader")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	out, err := os.Create(destPath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(out, hasher), resp.Body); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func extractBinaryFromZip(zipPath, binName, destPath string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Base(f.Name), binName) {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			return writeStreamToFile(rc, destPath, 0o755)
		}
	}
	return fmt.Errorf("%s not found in archive", binName)
}

func extractBinaryFromTarGz(tarGzPath, binName, destPath string) error {
	f, err := os.Open(tarGzPath)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag == tar.TypeReg && filepath.Base(hdr.Name) == binName {
			return writeStreamToFile(tr, destPath, 0o755)
		}
	}
	return fmt.Errorf("%s not found in archive", binName)
}

func writeStreamToFile(r io.Reader, destPath string, perm os.FileMode) error {
	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, r)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func checkDirWritable(dir string) error {
	probe := filepath.Join(dir, fmt.Sprintf(".gkit-write-test-%d", os.Getpid()))
	f, err := os.OpenFile(probe, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_ = f.Close()
	_ = os.Remove(probe)
	return nil
}

func atomicReplaceBinary(exePath, newBinPath string) error {
	dir := filepath.Dir(exePath)
	stagedPath := filepath.Join(dir, fmt.Sprintf(".%s.new.%d", filepath.Base(exePath), os.Getpid()))

	in, err := os.Open(newBinPath)
	if err != nil {
		return err
	}
	if err := writeStreamToFile(in, stagedPath, 0o755); err != nil {
		_ = in.Close()
		return err
	}
	_ = in.Close()
	defer os.Remove(stagedPath)

	if runtime.GOOS != "windows" {
		return os.Rename(stagedPath, exePath)
	}

	// Windows: rename running executable out of the way, move new binary into place, rollback on error.
	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)
	if err := os.Rename(exePath, oldPath); err != nil {
		return err
	}
	if err := os.Rename(stagedPath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath)
		return err
	}
	_ = os.Remove(oldPath) // May fail while current process holds handle; cleaned on next run.
	return nil
}
