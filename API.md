# github.com/ofamtools/o-gitkit — API Reference

Generated stripped-down Go API summary for agents (`apidoc`).

## `github.com/ofamtools/o-gitkit` (`package gitkit`)

Package gitkit provides a stdlib-only git CLI runner with guaranteed timeouts, clean environment isolation, process-group teardown, -z parsing, and a 9-method Kit.

### Constants
```go
const (
	DefaultTimeout	= 30 * time.Second
	ReadTimeout	= 20 * time.Second
	WriteTimeout	= 5 * time.Minute
	DefaultGrace	= 5 * time.Second
)
const BackupRefPrefix = "refs/gitkit/kept/"
```

### Functions
- `func CleanEnv(extra ...string) []string` — CleanEnv strips repo-redirecting, tracing, prompt, and locale vars (GIT_DIR, GIT_WORK_TREE, GIT_INDEX_FILE, GIT_COMMON_DIR, GIT_OBJECT_DIRECTORY, etc.) and sets GIT_TERMINAL_PRO...
- `func ParseDiffNamesZ(data []byte) []string` — ParseDiffNamesZ parses `git diff --name-only -z` output.
- `func ParseStatusV2Z(data []byte) (TreeStatus, []StatusEntry, error)` — ParseStatusV2Z parses `git status --porcelain=v2 -z --branch` output into TreeStatus and entries.
- `func SplitNUL(data []byte) []string` — SplitNUL splits NUL-delimited git output into non-empty entries while preserving whitespace.

### Types
#### `type Call`
Call configures one git invocation on a Runner.
```go
type Call struct {
	Dir			string
	GlobalArgs, Args	[]string
	Env			[]string
	Stdin			io.Reader
	Timeout, Grace		time.Duration
	OnStart			func(pid int)
}
```

#### `type CommitInfo`
CommitInfo is one commit entry returned by Kit.Log.
```go
type CommitInfo struct {
	Hash, Short, Author, Subject	string
	Date				int64
}
```

#### `type Error`
Error reports a failed git invocation with captured output and exit metadata.
```go
type Error struct {
	Args		[]string
	Stdout, Stderr	[]byte
	ExitCode	int
	TimedOut	bool
	Err		error
}
```
- `func (e *Error) Error() string`
- `func (e *Error) Unwrap() error`

#### `type Kit`
Kit is the 9-method git facade over one directory, backed by a canonical Runner.
```go
type Kit struct {
	// contains filtered or unexported fields
}
```
- `func NewKit(dir string, runner *Runner) *Kit` — NewKit constructs a Kit bound to dir using runner (or NewRunner() when nil).
- `func (k *Kit) AddWorktree(ctx context.Context, path, branch, base string) (bool, error)` — AddWorktree creates a worktree at path on branch (creating branch from base if absent).
- `func (k *Kit) Commit(ctx context.Context, message string, args ...string) (string, error)` — Commit creates a commit with message and optional extra flags.
- `func (k *Kit) Diff(ctx context.Context, args ...string) (string, error)` — Diff returns unified diff text with color, ext-diff, and textconv disabled.
- `func (k *Kit) Files(ctx context.Context) ([]StatusEntry, error)` — Files lists uncommitted and untracked paths via porcelain -z.
- `func (k *Kit) Log(ctx context.Context, limit int, rev string) ([]CommitInfo, error)` — Log returns up to limit commits reachable from rev (or HEAD when empty).
- `func (k *Kit) Merge(ctx context.Context, ref string, args ...string) (string, error)` — Merge merges ref into the current worktree.
- `func (k *Kit) PreviewMerge(ctx context.Context, ours, theirs string) (MergePreview, error)` — PreviewMerge computes an in-memory merge of ours and theirs via git merge-tree.
- `func (k *Kit) RemoveWorktree(ctx context.Context, path string, force bool) (string, error)` — RemoveWorktree saves a backup reference for the worktree's HEAD commit before removing path.
- `func (k *Kit) Status(ctx context.Context) (TreeStatus, error)` — Status reads worktree branch, upstream, and change counts via porcelain v2 -z.

#### `type MergePreview`
MergePreview reports the in-memory result of git merge-tree without touching the worktree.
```go
type MergePreview struct {
	Clean		bool
	Tree		string
	Conflicts	[]string
}
```

#### `type Option`
Option configures a Runner.
```go
type Option func(*Runner)
```
- `func WithEnv(env ...string) Option`
- `func WithGlobalArgs(args ...string) Option`
- `func WithGrace(d time.Duration) Option`
- `func WithTimeout(d time.Duration) Option`

#### `type Result`
Result holds captured output from a git invocation.
```go
type Result struct {
	Stdout, Stderr	[]byte
	ExitCode	int
}
```

#### `type Runner`
Runner executes git commands with guaranteed timeouts, clean env, and process-group isolation.
```go
type Runner struct {
	// contains filtered or unexported fields
}
```
- `func NewRunner(opts ...Option) *Runner` — NewRunner returns a Runner with safe defaults and optional overrides.
- `func (r *Runner) DiffNamesZ(ctx context.Context, dir string, extraArgs ...string) ([]string, error)` — DiffNamesZ runs `git diff --name-only -z` with optional extra flags/revisions and parses paths.
- `func (r *Runner) Exec(ctx context.Context, c Call) (Result, error)` — Exec executes one configured git Call.
- `func (r *Runner) ReadLimit(ctx context.Context, c Call, limit int64) (out []byte, cut bool, err error)` — ReadLimit streams git stdout up to limit bytes, canceling the process group if exceeded.
- `func (r *Runner) Run(ctx context.Context, dir string, args ...string) (Result, error)` — Run executes git in dir with the Runner's defaults.
- `func (r *Runner) StatusZ(ctx context.Context, dir string, extraArgs ...string) ([]StatusEntry, error)` — StatusZ runs `git status --porcelain -z` with optional extra flags and parses the entries.
- `func (r *Runner) Stream(ctx context.Context, c Call, consume func(io.Reader) error) error` — Stream executes one configured git Call and passes its stdout pipe to consume. If consume returns an error, the child process group is canceled and consume's error is returned.

#### `type StatusEntry`
StatusEntry is one path reported by NUL-delimited git status output.
```go
type StatusEntry struct {
	XY, Path, OrigPath			string
	Staged, Unstaged, Untracked, Conflict	bool
}
```
- `func ParseStatusZ(data []byte) ([]StatusEntry, error)` — ParseStatusZ parses `git status --porcelain -z` (v1) output safely, including renames and spaces.

#### `type TreeStatus`
TreeStatus summarizes a worktree's branch, upstream, and change counts.
```go
type TreeStatus struct {
	Branch		string	`json:"branch,omitempty"`
	Head		string	`json:"head,omitempty"`
	Detached	bool	`json:"detached,omitempty"`
	Upstream	string	`json:"upstream,omitempty"`
	Gone		bool	`json:"gone,omitempty"`
	Ahead		int	`json:"ahead"`
	Behind		int	`json:"behind"`
	Staged		int	`json:"staged"`
	Unstaged	int	`json:"unstaged"`
	Untracked	int	`json:"untracked"`
	Conflicts	int	`json:"conflicts"`
}
```
- `func (s TreeStatus) Changed() int`
- `func (s TreeStatus) Dirty() bool`


## `github.com/ofamtools/o-gitkit/worktree` (`package worktree`)

Package worktree provides deterministic, safe git worktree, branch, merge, clash-detection, atomic-push, and bisect operations built on github.com/ofamtools/o-gitkit.

### Constants
```go
const TryLimit = 30 * time.Minute
```

### Functions
- `func Canonical(path string) string` — Canonical resolves symlinks in path. For a path that no longer exists it resolves the longest existing ancestor, so /tmp/x and /private/tmp/x remain identical after x is removed.

### Types
#### `type Begin`
Begin is where a new branch began, and why there.
```go
type Begin struct {
	Commit	string
	Main	string
	Says	string

	Doubt	bool
}
```

#### `type Broken`
Broken is what came of trying a command with branches.
```go
type Broken struct {
	Breaking	[]string	`json:"breaking"`
	OnTop		string		`json:"onTop"`
	Output		string		`json:"output"`
	Tries		[]Try		`json:"tries"`
	FailsOn		Place		`json:"failsOn"`
}
```

#### `type Claim`
Claim says for which run a folder is made. The folder belongs to that run until the run lets it go or has ended.
```go
type Claim struct {
	// contains filtered or unexported fields
}
```
- `func ClaimFor(run string, goesOn func(ctx context.Context, run string) (bool, error)) Claim` — ClaimFor needs a way to tell whether another run still goes on. run is empty for a call from outside of a run: it owns nothing, and takes nothing away from a run either.

#### `type Clash`
Clash is two branches that change the same places.
```go
type Clash struct {
	Branch	string		`json:"branch"`
	With	string		`json:"with"`
	Files	[]string	`json:"files"`
	Why	string		`json:"why"`
}
```

#### `type Gate`
Gate decides whether an external shell command may start on this machine.
```go
type Gate func(ctx context.Context, command string) error
```

#### `type Kept`
Kept describes safety backup refs and notes produced by a worktree removal.
```go
type Kept struct {
	Ref	string			`json:"ref,omitempty"`
	Refs	map[string]string	`json:"refs,omitempty"`
	Notes	[]string		`json:"notes,omitempty"`
}
```

#### `type Layout`
Layout configures on-disk names, ref prefixes, and environment filters for a Repo. Zero fields fall back to clean gitkit defaults.
```go
type Layout struct {
	ToolName		string
	CommitLock		string
	MergeNote		string
	MergeStateDir		string
	WorktreesDir		string
	AsideSuffix		string
	KeptRefs		string
	StripEnvPrefixes	[]string
}
```

#### `type Leaving`
Leaving is a branch that went out and is to go, and what of it is still there.
```go
type Leaving struct {
	Name		string
	Folder		string
	Main		bool
	Here		string
	There		string
	Stays		string
	StaysThere	string
}
```

#### `type Merge`
Merge is a branch that came into main on the way to a tag.
```go
type Merge struct {
	Branch	string
	Commit	string
}
```

#### `type MergedSet`
MergedSet is what came of putting branches together.
```go
type MergedSet struct {
	Answer	string		`json:"answer"`
	Folder	string		`json:"folder"`
	Commit	string		`json:"commit"`
	Base	string		`json:"base"`
	Merged	[]string	`json:"merged"`
	Commits	[]string	`json:"commits"`
	Clashed	[]string	`json:"clashed"`
	Clashes	[]Clash		`json:"clashes"`
	Kept	string		`json:"kept"`
	Notes	[]string	`json:"notes"`
}
```

#### `type NamelessTagError`
NamelessTagError means that all is pushed, and only the tag has no name here yet.
```go
type NamelessTagError struct {
	// contains filtered or unexported fields
}
```
- `func (e *NamelessTagError) Error() string`
- `func (e *NamelessTagError) Unwrap() error`

#### `type Place`
Place is a branch and the commit that it had.
```go
type Place struct {
	Name	string	`json:"name"`
	Commit	string	`json:"commit"`
}
```

#### `type PushGate`
PushGate decides whether a git push may run (for example, to enforce a no-exec test mode).
```go
type PushGate func(ctx context.Context) error
```

#### `type Removal`
Removal configures one safe worktree removal.
```go
type Removal struct {
	Worktree	string
	Base		string
	Name		string
	Force		bool
	IgnoredTo	string

	Save	func(state json.RawMessage, kept Kept) error
}
```

#### `type Remover`
Remover safely removes a worktree (preserving unsaved work first) and recovers interrupted removals. Repo uses a built-in git-only Remover when none is configured via UseRemover.
```go
type Remover interface {
	Remove(ctx context.Context, req Removal) (Kept, error)
	Resume(ctx context.Context, state json.RawMessage) (ResumeResult, error)
	RestoreAside(ctx context.Context, home, aside, admin, repoDir string) error
	InPlace(state json.RawMessage) bool
	IsOwnLock(reason string) bool
}
```

#### `type Repo`
Repo is a git repository viewed from one checkout directory.
```go
type Repo struct {
	// contains filtered or unexported fields
}
```
- `func In(dir, pushKey string) *Repo` — In opens a Repo view rooted at dir. pushKey may be empty.
- `func (r *Repo) AskFirst(gate Gate)` — AskFirst sets the gate checked before an external command starts in FindBreaking. Without it, no external command is started.
- `func (r *Repo) BeforePush(gate PushGate)` — BeforePush sets an optional guard called before any git push or remote branch deletion.
- `func (r *Repo) BringIn(ctx context.Context, from string) (marked []string, why string, err error)` — BringIn merges a branch into the one that the folder is on.
- `func (r *Repo) CheckClash(ctx context.Context, base string, branches []string) ([]Clash, error)` — CheckClash says which branches clash with the base, and which of the others clash with each other when both are on the base. Nothing is written into the repo.
- `func (r *Repo) DropBranch(ctx context.Context, name, commit string) error` — DropBranch deletes a branch here, if it is still at this commit and open in no folder.
- `func (r *Repo) DropPushed(ctx context.Context, name, commit string) error` — DropPushed deletes a branch on the remote, if it is still at this commit there.
- `func (r *Repo) FindBreaking(ctx context.Context, base string, branches []string, onTop, command string, limit time.Duration) (Broken, error)` — FindBreaking finds the branch with which a command fails: first all (+ onTop if any) so a flake ends in 1 try, then all without onTop so an onTop break ends in 2 tries, then bas...
- `func (r *Repo) FinishMerge(ctx context.Context) (commit string, err error)` — FinishMerge makes the commit of the merge that is open in the folder, with all that was changed in its files.
- `func (r *Repo) GoesOutWith(ctx context.Context, commit, out string) bool` — GoesOutWith reports whether a commit is in the one that is to go out, and not yet in the main branch as it was last seen.
- `func (r *Repo) Head(ctx context.Context) (string, error)` — Head is the commit that the folder is at.
- `func (r *Repo) Holds(ctx context.Context, ref, branch string) bool` — Holds reports whether a commit that is known here by its full name has all of a local branch.
- `func (r *Repo) KeepIn(folder string)` — KeepIn sets where copies of git-ignored files are placed before a worktree is removed.
- `func (r *Repo) Leavings(ctx context.Context, branches []string) ([]Leaving, error)` — Leavings looks at branches after they went out.
- `func (r *Repo) LetGo(ctx context.Context, folder string, claim Claim, remove func() error) (own, gone bool, err error)` — LetGo lets a folder go that MergeSet made, for a run that has it or when that has ended.
- `func (r *Repo) MainIs(name string)` — MainIs sets the default main branch name (without remote prefix) for this repo.
- `func (r *Repo) MergeSet(ctx context.Context, base string, branches []string, into string, claim Claim) (MergedSet, error)` — MergeSet puts the branches on the base, one after the other, and leaves out what clashes with those before it.
- `func (r *Repo) MergedFor(ctx context.Context, newest string) (map[string][]Merge, error)` — MergedFor are the branches that were merged into main for each version tag, as far as the messages of the merges name them. It goes back from the newest tag.
- `func (r *Repo) MoveOn(ctx context.Context) error` — MoveOn takes the main folder of the repo to the main branch of origin, as it was last seen here. What is not saved there stays, and when it is in the way, nothing changes.
- `func (r *Repo) NewFolder(ctx context.Context, path, branch string) (Begin, error)` — NewFolder makes a folder with a new branch, which begins at the newest main branch of the remote.
- `func (r *Repo) NextTag(ctx context.Context, prefix, part string) (string, error)` — NextTag is the version after the newest one, here or on the remote.
- `func (r *Repo) Push(ctx context.Context, branches []string, tag, message, expected string) (commit string, err error)` — Push sends branches and a new tag, all of them or none, at the commit that is to go out.
- `func (r *Repo) SaveAndMoveOn(ctx context.Context, name string, quiet time.Duration) (branch string, err error)` — SaveAndMoveOn does the same after it put all that is not saved in the main folder, and the commits that only it has, on a new branch.
- `func (r *Repo) ShowOutput(to io.Writer)` — ShowOutput sends what a command writes there too, while it runs.
- `func (r *Repo) StripEnvPrefixes(prefixes ...string)` — StripEnvPrefixes appends extra environment variable prefixes to strip from FindBreaking commands.
- `func (r *Repo) TagAt(ctx context.Context, tag string) string` — TagAt is the commit at which a tag stands here, or empty when there is no such tag.
- `func (r *Repo) Touches(ctx context.Context, base, branch string, files []string) ([]string, error)` — Touches are the files on a list that a branch changes.
- `func (r *Repo) UseLayout(layout Layout)` — UseLayout configures on-disk naming, ref prefixes, and stripped env prefixes.
- `func (r *Repo) UseRemover(remover Remover)` — UseRemover installs a custom worktree Remover for safe removal and crash recovery. When nil, a built-in git-only remover is used.
- `func (r *Repo) VersionTags(ctx context.Context) ([]Tag, error)` — VersionTags are the tags here that are versions, in no order. Nobody asks the remote.

#### `type ResumeResult`
ResumeResult reports the outcome of resuming an interrupted worktree removal.
```go
type ResumeResult struct {
	Invalid	bool
	Back	bool
	InPlace	bool
	Where	string
	Kept	Kept
}
```

#### `type Tag`
Tag is a tag of the repo that is a version, such as v1.2.3.
```go
type Tag struct {
	Name	string
	Commit	string
	Date	time.Time
	Title	string
}
```

#### `type Try`
Try is one time that the command ran.
```go
type Try struct {
	What	string	`json:"what"`
	OK	bool	`json:"ok"`
	Result	string	`json:"result"`
	Seconds	int	`json:"seconds"`
}
```

