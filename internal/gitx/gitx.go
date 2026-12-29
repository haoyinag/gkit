package gitx

import (
	"bytes"
	"errors"
	"io"
	"os/exec"
	"strings"
)

// ExitError carries the underlying process exit code from git.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return "git command failed"
}

func (e *ExitError) Unwrap() error {
	return e.Err
}

// ExitCode extracts an integer exit code from err (defaulting to 1 for non-nil errors).
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *ExitError
	if errors.As(err, &ee) && ee.Code != 0 {
		return ee.Code
	}
	var execErr *exec.ExitError
	if errors.As(err, &execErr) {
		return execErr.ExitCode()
	}
	return 1
}

// Runner executes system git commands while inheriting user config, credentials, and SSH.
type Runner struct {
	Dir string
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

func (r *Runner) command(args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	if r.Dir != "" {
		cmd.Dir = r.Dir
	}
	return cmd
}

// RunStreaming runs git attached to the runner's standard streams.
func (r *Runner) RunStreaming(args ...string) error {
	cmd := r.command(args...)
	cmd.Stdin = r.In
	cmd.Stdout = r.Out
	cmd.Stderr = r.Err
	if err := cmd.Run(); err != nil {
		return &ExitError{Code: ExitCode(err), Err: err}
	}
	return nil
}

// RunStreamingNoInput runs git with Out/Err attached but without consuming Stdin
// so non-interactive git steps do not drain piped confirmation input.
func (r *Runner) RunStreamingNoInput(args ...string) error {
	cmd := r.command(args...)
	cmd.Stdout = r.Out
	cmd.Stderr = r.Err
	if err := cmd.Run(); err != nil {
		return &ExitError{Code: ExitCode(err), Err: err}
	}
	return nil
}

// Capture runs git and returns trimmed stdout. Stderr is captured separately and suppressed on success.
func (r *Runner) Capture(args ...string) (string, error) {
	out, _, err := r.CaptureWithStderr(args...)
	return out, err
}

// CaptureWithStderr runs git and returns trimmed stdout and stderr separately.
func (r *Runner) CaptureWithStderr(args ...string) (string, string, error) {
	cmd := r.command(args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return strings.TrimSpace(stdout.String()), strings.TrimSpace(stderr.String()), &ExitError{Code: ExitCode(err), Err: err}
	}
	return strings.TrimSpace(stdout.String()), strings.TrimSpace(stderr.String()), nil
}

// CaptureLines runs git and returns non-empty stdout lines (preserving exact line content).
func (r *Runner) CaptureLines(args ...string) ([]string, error) {
	cmd := r.command(args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, &ExitError{Code: ExitCode(err), Err: err}
	}
	raw := strings.ReplaceAll(stdout.String(), "\r\n", "\n")
	raw = strings.TrimSuffix(raw, "\n")
	if raw == "" {
		return nil, nil
	}
	return strings.Split(raw, "\n"), nil
}

// Quiet runs git discarding both stdout and stderr, returning any ExitError.
func (r *Runner) Quiet(args ...string) error {
	cmd := r.command(args...)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return &ExitError{Code: ExitCode(err), Err: err}
	}
	return nil
}

func (r *Runner) IsWorkTree() bool {
	out, err := r.Capture("rev-parse", "--is-inside-work-tree")
	return err == nil && out == "true"
}

func (r *Runner) TopLevel() (string, error) {
	return r.Capture("rev-parse", "--show-toplevel")
}

func (r *Runner) CurrentBranch() (string, error) {
	return r.Capture("branch", "--show-current")
}

func (r *Runner) ConfigGet(key string) (string, error) {
	return r.Capture("config", "--get", key)
}

func (r *Runner) ConfigSetLocal(key, value string) error {
	return r.Quiet("config", "--local", key, value)
}

func (r *Runner) CheckRefFormat(branch string) error {
	return r.Quiet("check-ref-format", "--branch", branch)
}

func (r *Runner) LocalBranches() ([]string, error) {
	return r.CaptureLines("for-each-ref", "--format=%(refname:lstrip=2)", "refs/heads/")
}

// BranchInfo holds summary metadata for a local branch (for annotated branch lists).
type BranchInfo struct {
	Name    string
	Current bool
	RelDate string
	Track   string
	Subject string
}

func (r *Runner) LocalBranchesByDate() ([]string, error) {
	return r.CaptureLines("for-each-ref", "--sort=-committerdate", "--format=%(refname:short)", "refs/heads")
}

// LocalBranchInfos returns local branches sorted by most recent commit with relative date, upstream track status, and subject.
func (r *Runner) LocalBranchInfos() ([]BranchInfo, error) {
	lines, err := r.CaptureLines("for-each-ref", "--sort=-committerdate", "--format=%(HEAD)%09%(refname:short)%09%(committerdate:relative)%09%(upstream:track)%09%(subject)", "refs/heads")
	if err != nil {
		return nil, err
	}
	infos := make([]BranchInfo, 0, len(lines))
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 5)
		if len(parts) < 2 || strings.TrimSpace(parts[1]) == "" {
			continue
		}
		info := BranchInfo{
			Current: strings.TrimSpace(parts[0]) == "*",
			Name:    strings.TrimSpace(parts[1]),
		}
		if len(parts) >= 3 {
			info.RelDate = strings.TrimSpace(parts[2])
		}
		if len(parts) >= 4 {
			info.Track = strings.TrimSpace(parts[3])
		}
		if len(parts) >= 5 {
			info.Subject = strings.TrimSpace(parts[4])
		}
		infos = append(infos, info)
	}
	return infos, nil
}

// MergedBranches returns the set of local branch names whose tip is reachable from HEAD.
func (r *Runner) MergedBranches() (map[string]bool, error) {
	lines, err := r.CaptureLines("branch", "--merged", "HEAD", "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}
	merged := make(map[string]bool, len(lines))
	for _, line := range lines {
		if name := strings.TrimSpace(line); name != "" {
			merged[name] = true
		}
	}
	return merged, nil
}

func (r *Runner) ConfigUnsetLocal(key string) error {
	return r.Quiet("config", "--local", "--unset", key)
}

func (r *Runner) LocalBranchExists(branch string) bool {
	return r.Quiet("show-ref", "--verify", "--quiet", "refs/heads/"+branch) == nil
}

// HasRemote reports whether the named Git remote is configured in this repository.
func (r *Runner) HasRemote(name string) bool {
	return r.Quiet("remote", "get-url", name) == nil
}

// RemoteBranchExists checks origin for refs/heads/<branch>.
// Returns (true, 0, nil) if present, (false, 2, nil) if absent, or (false, code, err) on query failure.
func (r *Runner) RemoteBranchExists(branch string) (bool, int, error) {
	err := r.Quiet("ls-remote", "--exit-code", "--heads", "origin", "refs/heads/"+branch)
	if err == nil {
		return true, 0, nil
	}
	code := ExitCode(err)
	if code == 2 {
		return false, 2, nil
	}
	return false, code, err
}

func (r *Runner) HasUpstream() bool {
	return r.Quiet("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}") == nil
}

func (r *Runner) ReflogSubjects() ([]string, error) {
	return r.CaptureLines("reflog", "show", "--format=%gs", "HEAD")
}

// BranchReflogSubjects returns reflog subject lines for a specific local branch (newest first).
func (r *Runner) BranchReflogSubjects(branch string) ([]string, error) {
	return r.CaptureLines("reflog", "show", "--format=%gs", "refs/heads/"+branch)
}

func (r *Runner) RevParseCommit(ref string) (string, error) {
	return r.Capture("rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
}

// RefMeta holds lightweight commit metadata for a Git ref.
type RefMeta struct {
	CommitterUnix int64
	RelDate       string
	Subject       string
}

// RemoteBranches queries the remote via `git ls-remote --heads <remote>` without mutating local refs.
func (r *Runner) RemoteBranches(remote string) ([]string, error) {
	if strings.TrimSpace(remote) == "" {
		remote = "origin"
	}
	lines, err := r.CaptureLines("ls-remote", "--heads", remote)
	if err != nil {
		return nil, err
	}
	const refPrefix = "refs/heads/"
	branches := make([]string, 0, len(lines))
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		ref := strings.TrimSpace(parts[1])
		if strings.HasPrefix(ref, refPrefix) {
			name := strings.TrimPrefix(ref, refPrefix)
			if name != "" {
				branches = append(branches, name)
			}
		}
	}
	return branches, nil
}

// RefMetas returns commit metadata keyed by branch name under the given ref prefix
// (e.g. "refs/heads/" with lstrip=2, or "refs/remotes/origin/" with lstrip=3).
func (r *Runner) RefMetas(refPrefix string, lstrip int) (map[string]RefMeta, error) {
	format := "%(refname:lstrip=2)%09%(committerdate:unix)%09%(committerdate:relative)%09%(subject)"
	if lstrip == 3 {
		format = "%(refname:lstrip=3)%09%(committerdate:unix)%09%(committerdate:relative)%09%(subject)"
	}
	lines, err := r.CaptureLines("for-each-ref", "--format="+format, refPrefix)
	if err != nil {
		return nil, err
	}
	out := make(map[string]RefMeta, len(lines))
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) < 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		if name == "" || name == "HEAD" {
			continue
		}
		var ts int64
		for _, ch := range strings.TrimSpace(parts[1]) {
			if ch >= '0' && ch <= '9' {
				ts = ts*10 + int64(ch-'0')
			} else {
				ts = 0
				break
			}
		}
		meta := RefMeta{CommitterUnix: ts}
		if len(parts) >= 3 {
			meta.RelDate = strings.TrimSpace(parts[2])
		}
		if len(parts) >= 4 {
			meta.Subject = strings.TrimSpace(parts[3])
		}
		out[name] = meta
	}
	return out, nil
}
