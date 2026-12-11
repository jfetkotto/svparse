package lint

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// Every rule of the package is in exactly one lane or in modelOnly, and
// every name there is a rule: a misspelt or missing name would leave a rule to
// run after the others, which is safe but slower, and hide that the lists are
// wrong.
func TestRuleLanes(t *testing.T) {
	where := map[string]int{}
	for name := range modelOnly {
		where[name]++
	}
	for _, names := range lanes {
		for _, name := range names {
			where[name]++
		}
	}
	for name, n := range where {
		if _, ok := Lookup(name); !ok {
			t.Errorf("%q is listed, but is not a rule", name)
		}
		if n > 1 {
			t.Errorf("%q is listed %d times", name, n)
		}
	}
	for _, r := range Rules() {
		if where[r.Name] == 0 {
			t.Errorf("rule %q is in no lane and not in modelOnly", r.Name)
		}
	}
}

// A rule that runs beside the others may not bind with an elaborated node's
// environment: reaching for one is a panic, which Run reports as an internal
// error of that rule, not a data race.
func TestModelOnlyRuleCannotSpecialize(t *testing.T) {
	r := Rule{Name: "unused-signal"}
	c := &Context{rule: &r, sh: &shared{}}
	for name, f := range map[string]func(){
		"eachSpecialization": func() { c.eachSpecialization(nil) },
		"defaultInstance":    func() { c.defaultInstance() },
	} {
		func() {
			defer func() {
				if p := recover(); p == nil || !strings.Contains(p.(string), "unused-signal") {
					t.Errorf("%s from a model-only rule: recovered %v, want a panic naming the rule", name, p)
				}
			}()
			f()
		}()
	}
}

// RuleTime is called once for each rule that ran, from Run's goroutine, though
// the rules run on several; the findings are those of a run without it.
func TestRuleTimeOncePerRule(t *testing.T) {
	src := `module top(input logic a, output logic y);
  logic unused_l;
  sub u(.i(a), .o(y));
endmodule
module sub(input logic i, output logic o);
  assign o = i + 2'd1;
endmodule
`
	plain := analyze(t, "t.sv", src, Config{})
	var mu sync.Mutex
	calls := map[string]int{}
	timed := analyzeWith(t, "t.sv", src, Config{}, func(rule string, _ time.Duration) {
		if !mu.TryLock() {
			t.Error("RuleTime called while another call was running")
			return
		}
		calls[rule]++
		mu.Unlock()
	})
	if len(plain) != len(timed) {
		t.Errorf("RuleTime changed the findings: %d against %d", len(timed), len(plain))
	}
	for _, r := range Rules() {
		if calls[r.Name] != 1 {
			t.Errorf("RuleTime called %d times for %s, want 1", calls[r.Name], r.Name)
		}
	}
}
