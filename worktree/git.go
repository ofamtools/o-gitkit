// Package worktree provides deterministic, safe git worktree, branch, merge, clash-detection,
// atomic-push, and bisect operations built on github.com/ofamtools/o-gitkit. It never forces a
// push over remote commits and never overwrites uncommitted or ignored files in a worktree.
package worktree

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ofamtools/o-gitkit"
)

const (
	gitLimit = 5 * time.Minute // for one git command; a large checkout or push takes long
	// stopGrace is how long a program has to clean up when it is to stop.
	stopGrace = 5 * time.Second
	// noHooks keeps managed scratch/merge folders independent of branch-supplied hooks.
	noHooks = "core.hooksPath=/dev/null"
	remote  = "origin"
)

// Layout configures on-disk names, ref prefixes, and environment filters for a Repo.
// Zero fields fall back to clean gitkit defaults.
type Layout struct {
	ToolName         string   // label used in messages, reflog entries, and temp dirs (default "gitkit")
	CommitLock       string   // lock filename inside git dir (default "gitkit-commit.lock")
	MergeNote        string   // note filename inside worktree admin dir (default "gitkit-merge-set.json")
	MergeStateDir    string   // directory inside git common dir for merge-folder intents (default "gitkit-merge-set")
	WorktreesDir     string   // sibling directory for auto-allocated merge folders (default ".gitkit-worktrees")
	AsideSuffix      string   // directory suffix used while moving a worktree aside for removal (default ".gitkit-removing")
	KeptRefs         string   // git ref prefix for safety backups (default gitkit.BackupRefPrefix)
	StripEnvPrefixes []string // extra env var prefixes stripped from FindBreaking commands ("GIT_" is always stripped)
}

// Gate decides whether an external shell command may start on this machine.
type Gate func(ctx context.Context, command string) error

func (g Gate) mayStart(ctx context.Context, command string) error {
	if g == nil {
		return errors.New("nothing was started: nobody asked whether this command is off limits")
	}
	return g(ctx, command)
}

// PushGate decides whether a git push may run (for example, to enforce a no-exec test mode).
type PushGate func(ctx context.Context) error

// Repo is a git repository viewed from one checkout directory.
type Repo struct {
	dir      string
	key      string // SSH private key path for remote operations; empty uses default git credentials
	out      io.Writer
	main     string // configured main branch without remote prefix; empty lets git decide
	kept     string // directory for copies of git-ignored files before worktree removal
	limit    time.Duration
	gate     Gate
	pushGate PushGate
	index    string // alternate GIT_INDEX_FILE when staging into a temporary copy
	rem      Remover
	layout   Layout
}

// In opens a Repo view rooted at dir. pushKey may be empty.
func In(dir, pushKey string) *Repo {
	return &Repo{dir: dir, key: pushKey, out: io.Discard, limit: gitLimit}
}

// AskFirst sets the gate checked before an external command starts in FindBreaking.
// Without it, no external command is started.
func (r *Repo) AskFirst(gate Gate) { r.gate = gate }

// BeforePush sets an optional guard called before any git push or remote branch deletion.
func (r *Repo) BeforePush(gate PushGate) { r.pushGate = gate }

// MainIs sets the default main branch name (without remote prefix) for this repo.
func (r *Repo) MainIs(name string) { r.main = name }

// KeepIn sets where copies of git-ignored files are placed before a worktree is removed.
func (r *Repo) KeepIn(folder string) { r.kept = folder }

// UseRemover installs a custom worktree Remover for safe removal and crash recovery.
// When nil, a built-in git-only remover is used.
func (r *Repo) UseRemover(remover Remover) { r.rem = remover }

// UseLayout configures on-disk naming, ref prefixes, and stripped env prefixes.
func (r *Repo) UseLayout(layout Layout) {
	layout.StripEnvPrefixes = slices.Clone(layout.StripEnvPrefixes)
	r.layout = layout
}

// StripEnvPrefixes appends extra environment variable prefixes to strip from FindBreaking commands.
func (r *Repo) StripEnvPrefixes(prefixes ...string) {
	r.layout.StripEnvPrefixes = append(r.layout.StripEnvPrefixes, prefixes...)
}

func (r *Repo) keeps() string { return r.kept }

func (r *Repo) toolName() string      { return cmp.Or(r.layout.ToolName, "gitkit") }
func (r *Repo) commitLock() string    { return cmp.Or(r.layout.CommitLock, "gitkit-commit.lock") }
func (r *Repo) mergeNote() string     { return cmp.Or(r.layout.MergeNote, "gitkit-merge-set.json") }
func (r *Repo) mergeStateDir() string { return cmp.Or(r.layout.MergeStateDir, "gitkit-merge-set") }
func (r *Repo) worktreesDir() string  { return cmp.Or(r.layout.WorktreesDir, ".gitkit-worktrees") }
func (r *Repo) asideSuffix() string   { return cmp.Or(r.layout.AsideSuffix, ".gitkit-removing") }
func (r *Repo) keptRefs() string      { return cmp.Or(r.layout.KeptRefs, gitkit.BackupRefPrefix) }
func (r *Repo) tempPrefix(kind string) string {
	return strings.ToLower(r.toolName()) + "-" + kind
}
func (r *Repo) reflogPrefix() string { return strings.ToLower(r.toolName()) + ": " }
func (r *Repo) authorEnv() []string {
	who := strings.ToLower(r.toolName())
	return []string{
		"GIT_AUTHOR_NAME=" + who, "GIT_AUTHOR_EMAIL=" + who + "@localhost",
		"GIT_COMMITTER_NAME=" + who, "GIT_COMMITTER_EMAIL=" + who + "@localhost",
	}
}
func (r *Repo) stripPrefixes() []string { return slices.Clone(r.layout.StripEnvPrefixes) }

func (r *Repo) remover() Remover {
	if r.rem != nil {
		return r.rem
	}
	return defaultRemover{repo: r}
}

// at returns a view of the same repo from another directory.
func (r *Repo) at(dir string) *Repo {
	return &Repo{
		dir:      dir,
		key:      r.key,
		out:      r.out,
		main:     r.main,
		kept:     r.kept,
		limit:    r.limit,
		gate:     r.gate,
		pushGate: r.pushGate,
		rem:      r.rem,
		layout:   r.layout,
	}
}

func (r *Repo) withLimit(d time.Duration) *Repo {
	cp := r.at(r.dir)
	cp.limit = d
	return cp
}

func (r *Repo) withIndex(idx string) *Repo {
	cp := r.at(r.dir)
	cp.index = idx
	return cp
}

// Canonical resolves symlinks in path. For a path that no longer exists it resolves the longest
// existing ancestor, so /tmp/x and /private/tmp/x remain identical after x is removed.
func Canonical(path string) string {
	if path == "" {
		return ""
	}
	path = filepath.Clean(path)
	rest := ""
	for cur := path; ; {
		if real, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return path
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// gitError is a git command that failed, with the reason that git gave.
type gitError struct {
	what string
	code int
	text string
	err  error
}

func (e *gitError) Error() string {
	if e.text == "" {
		return fmt.Sprintf("git %s: %v", e.what, e.err)
	}
	return fmt.Sprintf("git %s: %s", e.what, e.text)
}

func (e *gitError) Unwrap() error { return e.err }

func (e *gitError) exit() int { return e.code }

func exitCode(err error) int {
	if e := (*gitError)(nil); errors.As(err, &e) {
		return e.exit()
	}
	return -1
}

var urlLogin = regexp.MustCompile(`://[^/@\s]+@`)

// call configures non-default git execution parameters.
type call struct {
	env        []string
	stdin      string
	attributes string // commit from which gitattributes are read exclusively
}

func (c call) extraEnv() []string { return c.env }
func (c call) input() string      { return c.stdin }
func (c call) attrs() string      { return c.attributes }

func (r *Repo) git(ctx context.Context, args ...string) (string, error) {
	return r.run(ctx, call{}, args...)
}

func (r *Repo) ok(ctx context.Context, args ...string) bool {
	_, err := r.git(ctx, args...)
	return err == nil
}

var workRunner = gitkit.NewRunner(
	gitkit.WithTimeout(gitLimit),
	gitkit.WithGrace(stopGrace),
	gitkit.WithEnv("GIT_EDITOR=true", "GIT_MERGE_AUTOEDIT=no"),
)

func (r *Repo) run(ctx context.Context, c call, args ...string) (string, error) {
	var global []string
	if attr := c.attrs(); attr != "" {
		global = []string{"-c", "core.attributesFile=/dev/null", "--attr-source=" + attr}
	}
	env := slices.Clone(c.extraEnv())
	if r.index != "" {
		env = append(env, "GIT_INDEX_FILE="+r.index)
	}
	res, err := workRunner.Exec(ctx, gitkit.Call{
		Dir:        r.dir,
		GlobalArgs: global,
		Args:       args,
		Env:        env,
		Stdin:      strings.NewReader(c.input()),
		Timeout:    r.limit,
		Grace:      stopGrace,
	})
	if err == nil {
		return strings.TrimSuffix(string(res.Stdout), "\n"), nil
	}
	for args[0] == "-c" && len(args) > 2 {
		args = args[2:]
	}
	text := strings.TrimSpace(string(res.Stderr))
	if text == "" {
		text = strings.TrimSpace(string(res.Stdout)) // of a merge or a hook
	}
	code := res.ExitCode
	var gerr *gitkit.Error
	if errors.As(err, &gerr) {
		if gerr.TimedOut {
			text = strings.TrimSpace(fmt.Sprintf("it took longer than %v and was stopped. %s", r.limit, text))
		}
		err = gerr.Err
	}
	return string(res.Stdout), &gitError{what: args[0], code: code, text: urlLogin.ReplaceAllString(text, "://"), err: err}
}

// top is the folder of the checkout, and admin what git knows of this checkout alone.
func (r *Repo) top(ctx context.Context) (top, admin string, err error) {
	if top, err = r.git(ctx, "rev-parse", "--path-format=absolute", "--show-toplevel"); err != nil {
		return "", "", err
	}
	admin, err = r.git(ctx, "rev-parse", "--absolute-git-dir")
	return top, admin, err
}

// common is the .git folder that all checkouts share.
func (r *Repo) common(ctx context.Context) (string, error) {
	return r.git(ctx, "rev-parse", "--path-format=absolute", "--git-common-dir")
}

// Head is the commit that the folder is at.
func (r *Repo) Head(ctx context.Context) (string, error) {
	return r.git(ctx, "rev-parse", "--verify", "HEAD^{commit}")
}

// GoesOutWith reports whether a commit is in the one that is to go out, and not yet in the main branch as
// it was last seen.
func (r *Repo) GoesOutWith(ctx context.Context, commit, out string) bool {
	if commit == "" || !r.contains(ctx, commit, out) {
		return false
	}
	name, err := r.mainBranch(ctx)
	if err != nil {
		return true
	}
	main, err := r.find(ctx, name)
	return err != nil || !r.contains(ctx, commit, main.hash())
}

func (r *Repo) contains(ctx context.Context, commit, in string) bool {
	return r.ok(ctx, "merge-base", "--is-ancestor", commit, in)
}

// open is what is not committed in the folder, new files too.
func (r *Repo) open(ctx context.Context) ([]string, error) { return r.status(ctx, "all") }

// changed is the same without new files.
func (r *Repo) changed(ctx context.Context) ([]string, error) { return r.status(ctx, "no") }

func (r *Repo) status(ctx context.Context, untracked string) ([]string, error) {
	out, err := r.git(ctx, "status", "--porcelain", "-z", "--no-renames", "--untracked-files="+untracked)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, line := range nulList(out) {
		if len(line) > 3 {
			files = append(files, line[3:])
		}
	}
	return files, nil
}

func nulList(out string) []string {
	return gitkit.SplitNUL([]byte(out))
}

func short(commit string) string { return commit[:min(len(commit), 10)] }

func some(names []string) string {
	if len(names) > 5 {
		return strings.Join(names[:5], ", ") + fmt.Sprintf(" and %d more", len(names)-5)
	}
	return strings.Join(names, ", ")
}
