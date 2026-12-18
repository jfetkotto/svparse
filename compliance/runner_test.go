package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The runner starts itself as its workers, so the test binary must answer too.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "worker" {
		serve(os.Stdin, os.Stdout)
		return
	}
	os.Exit(m.Run())
}

func TestACrashNamesTheCaseAndTheRestStillRun(t *testing.T) {
	ok := filepath.Join(t.TempDir(), "a.sv")
	if err := os.WriteFile(ok, []byte("module m; endmodule\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var cases []*Case
	for range 40 {
		cases = append(cases, &Case{Job: Job{Files: []string{ok}, Elaborate: true}})
	}
	// Counting the errors of a file that is not there panics.
	cases[3].Job = Job{Root: t.TempDir(), Rel: "no-such.sv", ParseErrors: true}
	res := runJobs(cases)
	for i, r := range res {
		if (i == 3) != (r.Crash != "") {
			t.Errorf("case %d: crash %q", i, r.Crash)
		}
	}
	if !strings.Contains(res[3].Crash, "panic") {
		t.Errorf("no trace: %q", res[3].Crash)
	}
}

func TestJudgeLines(t *testing.T) {
	for _, tc := range []struct {
		want string
		got  []string
		out  string
	}{
		{"clean", nil, ""},
		{"3,12", []string{"3", "12"}, ""},
		{"clean", []string{"4"}, "false-reject extra=4"},
		{"4,9", nil, "false-accept missing=4,9"},
		{"4,9", []string{"9", "11"}, "wrong-line missing=4 extra=11"},
		{"t1:3", []string{"t0:3"}, "wrong-line missing=t1:3 extra=t0:3"},
	} {
		got := strings.Join(judgeLines(tc.want, tc.got), "; ")
		if got != tc.out {
			t.Errorf("judgeLines(%q, %q) = %q, want %q", tc.want, tc.got, got, tc.out)
		}
	}
}

func TestJudgeLRM(t *testing.T) {
	reject := &Test{Expect: "error", ErrorLines: []int{5}}
	for _, tc := range []struct {
		test     *Test
		accepted bool
		lines    []int
		want     []string
	}{
		{&Test{Expect: "pass"}, true, nil, nil},
		{&Test{Expect: "pass"}, false, []int{1}, []string{vFalseReject}},
		{reject, true, nil, []string{vFalseAccept}},
		{reject, false, []int{2}, []string{vWrongLine}},
		{reject, false, []int{2, 5}, nil},
	} {
		if got := judgeLRM(tc.test, tc.accepted, tc.lines); !slices.Equal(got, tc.want) {
			t.Errorf("judgeLRM(%q, %v, %v) = %q, want %q", tc.test.Expect, tc.accepted, tc.lines, got, tc.want)
		}
	}
}

func TestBaseline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.txt")
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, bad := range map[string]string{
		"no reason":        "s/a\tfalse-accept\n",
		"empty reason":     "s/a\tfalse-accept\t \n",
		"listed twice":     "s/a\tfalse-accept\tr\ns/a\tfalse-reject\tr\n",
		"a crash":          "s/a\tcrash\tr\n",
		"a wrong tree":     "s/a\twrong-tree\tr\n",
		"spaces, not tabs": "s/a false-accept r\n",
	} {
		write(bad)
		if _, err := readBaseline(path); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	write("# why\ns/fixed\tfalse-accept\tr\ns/same\tfalse-accept\tr\ns/same\tparse-errors 2\tr\n")
	b, err := readBaseline(path)
	if err != nil {
		t.Fatal(err)
	}
	cases := []*Case{{ID: "s/fixed"}, {ID: "s/same"}, {ID: "s/new"}}
	agree := [][]string{nil, {vFalseAccept, "parse-errors 2"}, nil}
	for _, tc := range []struct {
		name     string
		verdicts [][]string
		ok       bool
	}{
		{"a fixed case still listed", agree, false},
		{"a new difference", [][]string{{vFalseAccept}, agree[1], {vFalseReject}}, false},
		{"a changed verdict", [][]string{{vFalseAccept}, {vFalseAccept, "parse-errors 3"}, nil}, false},
		{"a crash", [][]string{{vFalseAccept}, agree[1], {vCrash}}, false},
		{"as listed", [][]string{{vFalseAccept}, agree[1], nil}, true},
	} {
		saved := suites
		suites = []Suite{{Name: "s"}}
		ok, err := compare("t", b, cases, tc.verdicts, nil, false)
		suites = saved
		if err != nil || ok != tc.ok {
			t.Errorf("%s: ok = %v, %v", tc.name, ok, err)
		}
	}

	// Pruning takes the line of the fixed case, and only that.
	saved := suites
	suites = []Suite{{Name: "s"}}
	defer func() { suites = saved }()
	if _, err := compare("t", b, cases, agree, nil, true); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if want := "# why\ns/same\tfalse-accept\tr\ns/same\tparse-errors 2\tr\n"; string(got) != want {
		t.Errorf("after prune: %q", got)
	}
}

func TestSlangSources(t *testing.T) {
	dir := t.TempDir()
	cpp := `TEST_CASE("One, two!") {
    auto tree = SyntaxTree::fromText(R"(
module m; endmodule
)");
    NO_COMPILATION_ERRORS;
}
TEST_CASE("Two trees") {
    auto a = SyntaxTree::fromText(R"x(a)")x"
);
    auto b = SyntaxTree::fromText(R"(b)");
    Compilation c;
    c.addSyntaxTree(a);
    c.addSyntaxTree(b);
}
TEST_CASE("Piece") {
    auto& text = R"(x + 1)";
    parseExpression(text);
}
`
	if err := os.WriteFile(filepath.Join(dir, "FooTests.cpp"), []byte(cpp), 0o644); err != nil {
		t.Fatal(err)
	}
	units, err := slangSources(dir)
	if err != nil || len(units) != 3 {
		t.Fatalf("%d units, %v", len(units), err)
	}
	if u := units[0]; u.name != "foo/one-two" || !u.clean || u.sources[0] != "\nmodule m; endmodule\n" {
		t.Errorf("%+v", u)
	}
	if u := units[1]; len(u.sources) != 2 || u.sources[0] != `a)"` {
		t.Errorf("%+v", u)
	}
	if units[2].why != "fragment" {
		t.Errorf("%+v", units[2])
	}
}
