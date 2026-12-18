package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

func init() {
	commands["survey"] = command{"survey <dir>", survey}
}

// survey runs the dropped token check over any sources, to find faults: it
// only reports.
func survey(args []string) error {
	if len(args) != 1 {
		return errorf("usage: survey <dir>")
	}
	var cases []*Case
	err := filepath.WalkDir(args[0], func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".sv" {
			return err
		}
		rel, err := filepath.Rel(args[0], path)
		cases = append(cases, &Case{ID: filepath.ToSlash(rel), Job: Job{Root: args[0], Rel: rel, Tokens: true}})
		return err
	})
	if err != nil {
		return err
	}
	for i, r := range runJobs(cases) {
		if r.Crash != "" {
			fmt.Printf("CRASH\t%s\t%s\n", cases[i].ID, firstLine(r.Crash))
		}
		for _, c := range r.Dropped {
			fmt.Printf("DROP\t%s\t%s\n", cases[i].ID, c)
		}
		for _, c := range r.Accepted {
			fmt.Printf("STRAY\t%s\t%s\n", cases[i].ID, c)
		}
	}
	return nil
}
