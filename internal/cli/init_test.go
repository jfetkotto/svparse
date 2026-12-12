package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/lint"
)

// The generated file has to load, and say what the defaults already are.
func TestDefaultConfigListsEveryRuleAtItsDefault(t *testing.T) {
	cfg, err := lint.LoadConfig(strings.NewReader(defaultConfig()))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Rules) != len(lint.Rules()) || len(cfg.Ignore) != 0 {
		t.Fatalf("%d rules of %d, ignore %v", len(cfg.Rules), len(lint.Rules()), cfg.Ignore)
	}
	for _, r := range lint.Rules() {
		if got := cfg.Rules[r.Name]; got != r.Severity.String() {
			t.Errorf("%s: %q, want %q", r.Name, got, r.Severity)
		}
	}
}

func TestInit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, configFile)
	if code, out, _ := run(t, "init", "--print", dir); code != 0 || out != defaultConfig() {
		t.Fatalf("--print: %d\n%s", code, out)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("--print wrote a file")
	}
	if code, _, errs := run(t, "init", dir); code != 0 {
		t.Fatalf("init: %d %s", code, errs)
	}
	write(t, dir, configFile, "rules: {}\n")
	if code, _, errs := run(t, "init", dir); code != 2 || !strings.Contains(errs, "--force") {
		t.Errorf("an existing file: %d %s", code, errs)
	}
	if data, _ := os.ReadFile(path); string(data) != "rules: {}\n" {
		t.Errorf("an existing file was changed: %q", data)
	}
	// Flags are accepted after the directory too.
	if code, _, errs := run(t, "init", dir, "--force"); code != 0 {
		t.Fatalf("--force: %d %s", code, errs)
	}
	if data, _ := os.ReadFile(path); string(data) != defaultConfig() {
		t.Errorf("--force did not replace the file: %q", data)
	}
	if code, _, _ := run(t, "init", dir, dir); code != 2 {
		t.Error("two directories")
	}
	if code, _, _ := run(t, "init", filepath.Join(dir, "missing")); code != 2 {
		t.Error("a missing directory")
	}
}
