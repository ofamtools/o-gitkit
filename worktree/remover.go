package worktree

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Removal configures one safe worktree removal.
type Removal struct {
	Worktree  string
	Base      string
	Name      string
	Force     bool
	IgnoredTo string
	// Save is called after safety copies are created and before the worktree is modified.
	// Returning an error aborts the removal leaving the worktree untouched.
	Save func(state json.RawMessage, kept Kept) error
}

// Kept describes safety backup refs and notes produced by a worktree removal.
type Kept struct {
	Ref   string            `json:"ref,omitempty"`
	Refs  map[string]string `json:"refs,omitempty"`
	Notes []string          `json:"notes,omitempty"`
}

// ResumeResult reports the outcome of resuming an interrupted worktree removal.
type ResumeResult struct {
	Invalid bool   // state is unusable or stale; callers should fall back to inspecting disk
	Back    bool   // worktree was restored to its original folder
	InPlace bool   // worktree currently resides in its original folder
	Where   string // folder holding what remains of the worktree
	Kept    Kept   // safety copies if the removal completed
}

// Remover safely removes a worktree (preserving unsaved work first) and recovers interrupted
// removals. Repo uses a built-in git-only Remover when none is configured via UseRemover.
type Remover interface {
	Remove(ctx context.Context, req Removal) (Kept, error)
	Resume(ctx context.Context, state json.RawMessage) (ResumeResult, error)
	RestoreAside(ctx context.Context, home, aside, admin, repoDir string) error
	InPlace(state json.RawMessage) bool
	IsOwnLock(reason string) bool
}

type defaultRemover struct {
	repo *Repo
}

type defaultRemovalState struct {
	Home  string `json:"home"`
	Aside string `json:"aside"`
	Admin string `json:"admin"`
	Repo  string `json:"repo"`
	Head  string `json:"head,omitempty"`
	Kept  Kept   `json:"kept,omitempty"`
}

func (d defaultRemover) lockPrefix() string {
	return d.repo.toolName() + " is removing it"
}

func (d defaultRemover) IsOwnLock(reason string) bool {
	return strings.HasPrefix(strings.TrimSpace(reason), d.lockPrefix())
}

func (d defaultRemover) InPlace(raw json.RawMessage) bool {
	var st defaultRemovalState
	if json.Unmarshal(raw, &st) != nil || st.Home == "" || st.Aside == "" {
		return false
	}
	return !there(st.Aside) && there(filepath.Join(st.Home, ".git"))
}

func (d defaultRemover) Remove(ctx context.Context, req Removal) (Kept, error) {
	in := d.repo.at(req.Worktree)
	top, admin, err := in.top(ctx)
	if err != nil {
		return Kept{}, fmt.Errorf("nothing is removed: %w", err)
	}
	common, err := in.common(ctx)
	if err != nil {
		return Kept{}, fmt.Errorf("nothing is removed: %w", err)
	}
	head, err := in.Head(ctx)
	if err != nil {
		return Kept{}, fmt.Errorf("nothing is removed: %w", err)
	}
	files, err := in.open(ctx)
	if err != nil {
		return Kept{}, fmt.Errorf("nothing is removed: %w", err)
	}
	unmergedHead := head != "" && (req.Base == "" || !d.repo.contains(ctx, head, req.Base))
	dirty := len(files) > 0
	if !req.Force && (dirty || unmergedHead) {
		return Kept{}, fmt.Errorf("nothing is removed: %s has unsaved work (files=%d, unmerged=%v)", top, len(files), unmergedHead)
	}

	var kept Kept
	if unmergedHead || dirty {
		refBase := fmt.Sprintf("%s%s-%s", d.repo.keptRefs(), sanitizeRefPart(req.Name), time.Now().UTC().Format("20060102-150405.000"))
		kept = Kept{Ref: refBase, Refs: map[string]string{}}
		if unmergedHead {
			headRef := refBase + "/head"
			if _, err := d.repo.git(ctx, "update-ref", headRef, head); err != nil {
				return Kept{}, fmt.Errorf("nothing is removed: no copy could be made: %w", err)
			}
			kept.Refs[headRef] = head
		}
		if dirty {
			snap, err := d.snapshotFiles(ctx, in, admin, head)
			if err != nil {
				return Kept{}, fmt.Errorf("nothing is removed: no copy could be made: %w", err)
			}
			filesRef := refBase + "/files"
			if _, err := d.repo.git(ctx, "update-ref", filesRef, snap); err != nil {
				return Kept{}, fmt.Errorf("nothing is removed: no copy could be made: %w", err)
			}
			kept.Refs[filesRef] = snap
		}
	}

	aside := top + d.repo.asideSuffix()
	st := defaultRemovalState{
		Home:  top,
		Aside: aside,
		Admin: admin,
		Repo:  strings.TrimSuffix(common, "/.git"),
		Head:  head,
		Kept:  kept,
	}
	rawState, err := json.Marshal(st)
	if err != nil {
		return Kept{}, fmt.Errorf("nothing is removed: %w", err)
	}
	if req.Save != nil {
		if err := req.Save(rawState, kept); err != nil {
			return Kept{}, fmt.Errorf("nothing is removed: %w", err)
		}
	}

	ctx = context.WithoutCancel(ctx)
	d.unlockOwn(ctx, admin, top)
	reason := d.lockPrefix() + ". Its folder is " + top + " or " + aside
	if _, err := d.repo.git(ctx, "worktree", "lock", "--reason", reason, top); err != nil {
		return Kept{}, fmt.Errorf("nothing is removed: %w", err)
	}
	if there(aside) {
		d.unlockOwn(ctx, admin, top)
		return Kept{}, fmt.Errorf("nothing is removed: %s is in the way", aside)
	}
	if err := os.Rename(top, aside); err != nil {
		d.unlockOwn(ctx, admin, top)
		return Kept{}, fmt.Errorf("nothing is removed: %w", err)
	}
	_ = os.Remove(filepath.Join(aside, ".git"))
	if err := os.RemoveAll(aside); err != nil {
		return kept, fmt.Errorf("the folder is now %s, and part of it is still there: %w", aside, err)
	}
	if _, err := d.repo.git(ctx, "worktree", "remove", "--force", "--force", "--", top); err != nil && there(admin) {
		if rerr := os.RemoveAll(admin); rerr != nil {
			return kept, errors.Join(err, rerr)
		}
	}
	return kept, nil
}

func (d defaultRemover) snapshotFiles(ctx context.Context, in *Repo, admin, head string) (string, error) {
	tmpDir, err := os.MkdirTemp("", d.repo.tempPrefix("index-"))
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)
	tmpIdx := filepath.Join(tmpDir, "index")
	if raw, err := os.ReadFile(filepath.Join(admin, "index")); err == nil {
		if err := os.WriteFile(tmpIdx, raw, 0o600); err != nil {
			return "", err
		}
	}
	indexed := in.withIndex(tmpIdx)
	if _, err := indexed.git(ctx, "add", "-A"); err != nil {
		return "", err
	}
	tree, err := indexed.git(ctx, "write-tree")
	if err != nil {
		return "", err
	}
	args := []string{"commit-tree", tree}
	if head != "" {
		args = append(args, "-p", head)
	}
	args = append(args, "-m", "Snapshot of unsaved files before worktree removal")
	return indexed.run(ctx, call{env: d.repo.authorEnv()}, args...)
}

func (d defaultRemover) unlockOwn(ctx context.Context, admin, home string) {
	if raw, err := os.ReadFile(filepath.Join(admin, "locked")); err == nil && d.IsOwnLock(string(raw)) {
		_, _ = d.repo.git(ctx, "worktree", "unlock", home)
	}
}

func (d defaultRemover) RestoreAside(ctx context.Context, home, aside, admin, _ string) error {
	if err := os.Rename(aside, home); err != nil {
		return err
	}
	d.unlockOwn(ctx, admin, home)
	return nil
}

func (d defaultRemover) Resume(ctx context.Context, raw json.RawMessage) (ResumeResult, error) {
	var st defaultRemovalState
	if json.Unmarshal(raw, &st) != nil || !filepath.IsAbs(st.Home) || st.Aside != st.Home+d.repo.asideSuffix() || !filepath.IsAbs(st.Admin) {
		return ResumeResult{Invalid: true}, nil
	}
	ctx = context.WithoutCancel(ctx)
	hasAside := there(st.Aside)
	hasHomeGit := there(filepath.Join(st.Home, ".git"))
	switch {
	case !hasAside && hasHomeGit:
		d.unlockOwn(ctx, st.Admin, st.Home)
		return ResumeResult{Back: true, InPlace: true, Where: st.Home}, nil
	case !hasAside:
		_, _ = d.repo.git(ctx, "worktree", "remove", "--force", "--force", "--", st.Home)
		if there(st.Admin) {
			_ = os.RemoveAll(st.Admin)
		}
		return ResumeResult{Back: false, InPlace: false, Where: st.Home, Kept: st.Kept}, nil
	case there(filepath.Join(st.Aside, ".git")):
		if err := d.RestoreAside(ctx, st.Home, st.Aside, st.Admin, st.Repo); err != nil {
			return ResumeResult{Where: st.Aside, Kept: st.Kept}, err
		}
		return ResumeResult{Back: true, InPlace: true, Where: st.Home}, nil
	default:
		if err := os.RemoveAll(st.Aside); err != nil {
			return ResumeResult{Where: st.Aside, Kept: st.Kept}, err
		}
		_, _ = d.repo.git(ctx, "worktree", "remove", "--force", "--force", "--", st.Home)
		if there(st.Admin) {
			_ = os.RemoveAll(st.Admin)
		}
		return ResumeResult{Back: false, InPlace: false, Where: st.Home, Kept: st.Kept}, nil
	}
}

func sanitizeRefPart(s string) string {
	return cmp.Or(strings.Trim(strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, s), "-"), "worktree")
}
