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
	f, err := os.Open("clauses.txt")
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

func cmdCoverage(args []string) error {
	fs := flag.NewFlagSet("coverage", flag.ExitOnError)
	chapter := fs.String("chapter", "", "only this chapter (or annex letter)")
	missing := fs.Bool("missing", false, "list the clauses without a test")
	fs.Parse(args)
	titles, order, err := loadClauses()
	if err != nil {
		return err
	}
	tests, err := loadTests()
	if err != nil {
		return err
	}
	count := map[string]int{}
	for _, t := range tests {
		for _, c := range t.Clauses {
			count[c]++
		}
	}
	total, covered := map[string]int{}, map[string]int{}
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
		if total[ch] == 0 {
			chapters = append(chapters, ch)
		}
		total[ch]++
		if count[c] > 0 {
			covered[ch]++
		} else if *missing {
			fmt.Printf("%s\t%s\n", c, titles[c])
		}
	}
	sort.Slice(chapters, func(i, j int) bool { return chapterLess(chapters[i], chapters[j]) })
	all, got := 0, 0
	for _, ch := range chapters {
		fmt.Printf("%-3s %-52s %4d / %-4d\n", ch, titles[ch], covered[ch], total[ch])
		all += total[ch]
		got += covered[ch]
	}
	fmt.Printf("    %-52s %4d / %-4d (%d tests)\n", "total", got, all, len(tests))
	return nil
}
