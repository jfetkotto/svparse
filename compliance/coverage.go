package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// loadClauses reads clauses.txt: the title of each clause, and their order.
func loadClauses() (map[string]string, []string, error) {
	f, err := os.Open("lrm/clauses.txt")
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	titles := map[string]string{}
	var order []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.HasPrefix(sc.Text(), "#") {
			continue
		}
		n, t, ok := strings.Cut(sc.Text(), "\t")
		if ok {
			titles[n] = t
			order = append(order, n)
		}
	}
	return titles, order, sc.Err()
}

// chapterOf is the first component of a clause number: "6" of "6.20.2".
func chapterOf(c string) string {
	n, _, _ := strings.Cut(c, ".")
	return n
}

func chapterLess(a, b string) bool {
	x, ea := strconv.Atoi(a)
	y, eb := strconv.Atoi(b)
	switch {
	case ea == nil && eb == nil:
		return x < y
	case ea == nil:
		return true
	case eb == nil:
		return false
	}
	return a < b
}

// loadNotApplicable reads notapplicable.txt: clause numbers (a clause and
// everything under it) that no SystemVerilog source test can cover, such as the
// C headers and the VPI object model, each with the reason.
func loadNotApplicable() ([]string, error) {
	b, err := os.ReadFile("lrm/notapplicable.txt")
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		p, _, _ := strings.Cut(l, "\t")
		out = append(out, p)
	}
	return out, nil
}

func notApplicable(c string, list []string) bool {
	for _, p := range list {
		if c == p || strings.HasPrefix(c, p+".") {
			return true
		}
	}
	return false
}

// dedicatedMax is the most clauses a test may cite and still count as a test
// of each of them.
const dedicatedMax = 2

func init() {
	commands["coverage"] = command{"coverage [-chapter N] [-missing|-shared]", cmdCoverage}
}

func cmdCoverage(args []string) error {
	fs := flag.NewFlagSet("coverage", flag.ContinueOnError)
	chapter := fs.String("chapter", "", "only this chapter (or annex letter)")
	missing := fs.Bool("missing", false, "list the clauses without a test")
	shared := fs.Bool("shared", false, "list the clauses cited only by tests that cite more than two clauses")
	if err := fs.Parse(args); err != nil {
		return err
	}
	titles, order, err := loadClauses()
	if err != nil {
		return err
	}
	tests, err := loadTests()
	if err != nil {
		return err
	}
	na, err := loadNotApplicable()
	if err != nil {
		return err
	}
	// A test citing at most dedicatedMax clauses is one of their own: it
	// shows the clause works, where a test citing many shows only that the
	// clauses can be written together.
	count, dedicated := map[string]int{}, map[string]int{}
	for _, t := range tests {
		for _, c := range t.Clauses {
			count[c]++
			if len(t.Clauses) <= dedicatedMax {
				dedicated[c]++
			}
		}
	}
	total, covered, own := map[string]int{}, map[string]int{}, map[string]int{}
	skipped := 0
	var chapters []string
	hasChildren := map[string]bool{}
	for _, c := range order {
		if c != chapterOf(c) {
			hasChildren[chapterOf(c)] = true
		}
	}
	for _, c := range order {
		ch := chapterOf(c)
		if *chapter != "" && ch != *chapter {
			continue
		}
		if c == ch && hasChildren[ch] { // a heading with subclauses is not a clause of its own
			continue
		}
		if notApplicable(c, na) {
			skipped++
			continue
		}
		if total[ch] == 0 {
			chapters = append(chapters, ch)
		}
		total[ch]++
		if count[c] > 0 {
			covered[ch]++
		} else if *missing {
			fmt.Printf("%s\t%s\n", c, titles[c])
		}
		if dedicated[c] > 0 {
			own[ch]++
		} else if *shared && count[c] > 0 {
			fmt.Printf("%s\t%s\n", c, titles[c])
		}
	}
	sort.Slice(chapters, func(i, j int) bool { return chapterLess(chapters[i], chapters[j]) })
	if *missing || *shared {
		return nil
	}
	all, got, mine := 0, 0, 0
	fmt.Printf("%-3s %-52s %6s %9s %6s\n", "", "", "cited", "dedicated", "of")
	for _, ch := range chapters {
		fmt.Printf("%-3s %-52s %6d %9d %6d\n", ch, titles[ch], covered[ch], own[ch], total[ch])
		all += total[ch]
		got += covered[ch]
		mine += own[ch]
	}
	fmt.Printf("    %-52s %6d %9d %6d (%d tests, %d clauses not applicable)\n", "total", got, mine, all, len(tests), skipped)
	return nil
}
