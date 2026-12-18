package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// A Baseline lists the known differences, a line each: case, verdict (with any
// detail) and reason, separated by tabs. A line starting with '#' is a comment.
type Baseline struct {
	Path    string
	Entries map[[2]string]Entry // by case and group
}

type Entry struct{ Verdict, Reason string }

const (
	svparseBaseline = "baseline/svparse.txt"
	slangBaseline   = "baseline/slang.txt"
	clauseBaseline  = "baseline/clauses-cited.txt"
)

func readBaseline(path string) (*Baseline, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b := &Baseline{Path: path, Entries: map[[2]string]Entry{}}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || fields[0] == "" || fields[1] == "" || strings.TrimSpace(fields[2]) == "" {
			return nil, fmt.Errorf("%s:%d: want case<TAB>verdict<TAB>reason", path, n)
		}
		if neverListed(fields[1]) {
			return nil, fmt.Errorf("%s:%d: %s cannot be listed, only fixed", path, n, fields[1])
		}
		key := [2]string{fields[0], group(fields[1])}
		if _, dup := b.Entries[key]; dup {
			return nil, fmt.Errorf("%s:%d: %s is listed twice", path, n, fields[0])
		}
		b.Entries[key] = Entry{fields[1], fields[2]}
	}
	return b, sc.Err()
}

// remove deletes the lines of the keys and touches nothing else: a fix may
// shorten a baseline, only a person may change it otherwise.
func (b *Baseline) remove(keys map[[2]string]bool) error {
	if len(keys) == 0 {
		return nil
	}
	data, err := os.ReadFile(b.Path)
	if err != nil {
		return err
	}
	var keep []string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		f := strings.Split(line, "\t")
		if len(f) == 3 && !strings.HasPrefix(line, "#") && keys[[2]string{f[0], group(f[1])}] {
			continue
		}
		keep = append(keep, line)
	}
	return os.WriteFile(b.Path, []byte(strings.Join(keep, "\n")+"\n"), 0o644)
}
