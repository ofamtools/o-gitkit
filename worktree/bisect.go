package worktree

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// bisectProbe runs a trial on the subset of branch indices in with and returns its outcome.
type bisectProbe func(what string, with []int) (outcome, error)

// bisectFind locates a breaking branch (or topName / baseName) using inverted O(1) checks followed
// by O(log N) binary search and pair-interaction narrowing.
func bisectFind(baseName string, names []string, topName string, run bisectProbe) (blamed string, onTop, baseFailed, undecided bool, err error) {
	n := len(names)
	all := make([]int, n)
	for i := range n {
		all[i] = i
	}
	if topName != "" {
		got, err := run(fmt.Sprintf("with all of them and %q", topName), append(slices.Clone(all), n))
		if err != nil || got == passed {
			return "", false, false, false, err
		}
		if got == tooLong {
			return "", false, false, true, nil
		}
	}
	if n > 0 {
		got, err := run(bisectLabel(baseName, names, all), all)
		if err != nil {
			return "", false, false, false, err
		}
		if got == passed {
			return "", topName != "", false, false, nil
		}
		if got == tooLong {
			return "", false, false, true, nil
		}
	}
	got, err := run("only "+baseName, nil)
	switch {
	case err != nil:
		return "", false, false, false, err
	case got == tooLong:
		return "", false, false, true, nil
	case got == failed:
		return "", false, true, false, nil
	case n == 0:
		return "", topName != "", false, false, nil
	case n == 1:
		return names[0], false, false, false, nil
	}
	return bisectSearchHalf(baseName, names, all, run)
}

func bisectSearchHalf(baseName string, names []string, set []int, run bisectProbe) (string, bool, bool, bool, error) {
	mid := len(set) / 2
	left, right := set[:mid], set[mid:]
	lg, err := run(bisectLabel(baseName, names, left), left)
	if err != nil {
		return "", false, false, false, err
	}
	if lg == failed {
		if len(left) == 1 {
			return names[left[0]], false, false, false, nil
		}
		return bisectSearchHalf(baseName, names, left, run)
	}
	rg, err := run(bisectLabel(baseName, names, right), right)
	if err != nil {
		return "", false, false, false, err
	}
	if rg == failed {
		if len(right) == 1 {
			return names[right[0]], false, false, false, nil
		}
		return bisectSearchHalf(baseName, names, right, run)
	}
	if lg == tooLong || rg == tooLong {
		return "", false, false, true, nil
	}
	// Both halves pass alone while their union fails: narrow an interacting branch (later first).
	for _, pair := range [][2][]int{{left, right}, {right, left}} {
		culprit, timedOut, err := bisectNarrow(baseName, names, pair[0], pair[1], run)
		if err != nil || timedOut {
			return "", false, false, timedOut, err
		}
		name := names[culprit]
		without := slices.DeleteFunc(slices.Clone(set), func(i int) bool { return i == culprit })
		what := bisectLabel(baseName, names, without)
		if len(set) == len(names) {
			what = "without " + name
		}
		got, err := run(what, without)
		if err != nil {
			return "", false, false, false, err
		}
		if got == passed {
			return name, false, false, false, nil
		}
		if got == tooLong {
			return "", false, false, true, nil
		}
	}
	return "", false, false, false, errors.New("each branch passes alone, all of them together fail, and leaving out one does not help")
}

func bisectNarrow(baseName string, names []string, fixed, cand []int, run bisectProbe) (int, bool, error) {
	cur := slices.Clone(fixed)
	for len(cand) > 1 {
		m := len(cand) / 2
		probe := slices.Concat(cur, cand[:m])
		slices.Sort(probe)
		got, err := run(bisectLabel(baseName, names, probe), probe)
		if err != nil {
			return 0, false, err
		}
		if got == tooLong {
			return 0, true, nil
		}
		if got == failed {
			cand = cand[:m]
		} else {
			cur, cand = probe, cand[m:]
		}
	}
	return cand[0], false, nil
}

func bisectLabel(baseName string, names []string, with []int) string {
	switch len(with) {
	case 0:
		return "only " + baseName
	case 1:
		return "with " + names[with[0]]
	case len(names):
		return "with all of them"
	}
	picked := make([]string, len(with))
	for i, idx := range with {
		picked[i] = names[idx]
	}
	if len(picked) > 5 {
		return "with " + strings.Join(picked[:5], ", ") + fmt.Sprintf(" and %d more", len(picked)-5)
	}
	return "with " + strings.Join(picked, ", ")
}
