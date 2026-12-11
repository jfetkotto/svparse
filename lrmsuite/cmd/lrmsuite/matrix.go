package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var matrixTools = []string{"svparse2", "svparse0", "slang", "verilator", "svlint"}

// cmdMatrix writes results/matrix.md: for each chapter, how many tests each
// tool agrees with the LRM on.
func cmdMatrix() error {
	tests, err := loadTests()
	if err != nil {
		return err
	}
	titles, _, err := loadClauses()
	if err != nil {
		return err
	}
	verdicts := map[string]map[string]string{}
	for _, name := range matrixTools {
		f, err := os.Open(filepath.Join("results", name+".tsv"))
		if err != nil {
			continue
		}
		m := map[string]string{}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			p := strings.Split(sc.Text(), "\t")
			if len(p) >= 2 {
				m[p[0]] = p[1]
			}
		}
		f.Close()
		verdicts[name] = m
	}
	perChapter := map[string]int{}
	agree := map[string]map[string]int{}
	var chapters []string
	for _, t := range tests {
		if perChapter[t.Chapter] == 0 {
			chapters = append(chapters, t.Chapter)
		}
		perChapter[t.Chapter]++
		for name, m := range verdicts {
			if agree[name] == nil {
				agree[name] = map[string]int{}
			}
			if m[t.Path] == vOK {
				agree[name][t.Chapter]++
			}
		}
	}
	sort.Slice(chapters, func(i, j int) bool { return chapterLess(chapters[i], chapters[j]) })
	var b strings.Builder
	b.WriteString("# LRM suite results\n\nTests each tool agrees with the LRM on, by chapter. Written by `lrmsuite matrix`.\n\n")
	b.WriteString("| Chapter | Tests |")
	var cols []string
	for _, n := range matrixTools {
		if verdicts[n] != nil {
			cols = append(cols, n)
			b.WriteString(" " + n + " |")
		}
	}
	b.WriteString("\n|---|---:|" + strings.Repeat("---:|", len(cols)) + "\n")
	tot := map[string]int{}
	all := 0
	for _, ch := range chapters {
		fmt.Fprintf(&b, "| %s %s | %d |", ch, titles[ch], perChapter[ch])
		all += perChapter[ch]
		for _, n := range cols {
			fmt.Fprintf(&b, " %d |", agree[n][ch])
			tot[n] += agree[n][ch]
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "| **Total** | **%d** |", all)
	for _, n := range cols {
		fmt.Fprintf(&b, " **%d** |", tot[n])
	}
	b.WriteString("\n")
	return os.WriteFile(filepath.Join("results", "matrix.md"), []byte(b.String()), 0o644)
}
