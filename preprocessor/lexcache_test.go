package preprocessor

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestLexCacheKeepComments(t *testing.T) {
	const src = "// root\n`include \"defs.svh\"\nwire [`W-1:0] w;\n"
	const header = "`define W 8\nwire a; /* first */\n"
	const edited = "`define W 16\n\n  // edited\nwire b; /* unfinished"
	check := func(cache *LexCache, text string, keep bool) {
		t.Helper()
		r := &fakeResolver{files: map[string]string{"defs.svh": text}}
		opts := Options{KeepComments: keep, RecordReferences: true}
		want := PreprocessDetailed("root.sv", src, r, opts)
		opts.Lexed = cache
		got := PreprocessDetailed("root.sv", src, r, opts)
		if !reflect.DeepEqual(got.Comments, want.Comments) {
			t.Errorf("KeepComments=%t: comments %+v, want %+v", keep, got.Comments, want.Comments)
			return
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("KeepComments=%t, header %q: cached %+v, fresh %+v", keep, text, got, want)
		}
	}
	for _, first := range []bool{false, true} {
		for _, second := range []bool{false, true} {
			cache := &LexCache{}
			for _, text := range []string{header, edited} {
				check(cache, text, first)
				check(cache, text, second)
				check(cache, text, true)
			}
		}
	}

	cache := &LexCache{}
	check(cache, header, false)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() { check(cache, header, i%2 == 0) })
	}
	wg.Wait()
}

// A header's defines are read again for every file that includes it; with a
// LexCache a body that spans lines is collected once and shared, and one that
// does not is the cached tokens themselves. Neither may change what a file
// preprocesses to, even with files preprocessed in parallel.
func TestLexCacheSharesDefineBodies(t *testing.T) {
	r := &fakeResolver{files: map[string]string{
		"defs.svh": "`ifndef DEFS\n`define DEFS\n" +
			"`define ONE(a) (a + 1)\n" +
			"`define MULTI(a, b) \\\n  a = b; \\\n  /* note \\ here */ b = a\n" +
			"`define STR(x) `\"x`\"\n" +
			"`define EMPTY\n" +
			"`define TAIL(n) wire n``_w; \\\n\n" +
			"`endif\n",
	}}
	files := make([]string, 8)
	for i := range files {
		files[i] = fmt.Sprintf("`include \"defs.svh\"\nmodule m%d; logic x, y; initial begin `MULTI(x, y); end assign x = `ONE(%d); `TAIL(t%d) string s = `STR(m%d); `EMPTY endmodule\n", i, i, i, i)
	}
	want := make([]Result, len(files))
	for i, f := range files {
		want[i] = PreprocessDetailed(fmt.Sprintf("f%d.sv", i), f, r, Options{})
	}
	cache := &LexCache{}
	for round := 0; round < 2; round++ {
		got := make([]Result, len(files))
		var wg sync.WaitGroup
		for i, f := range files {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got[i] = PreprocessDetailed(fmt.Sprintf("f%d.sv", i), f, r, Options{Lexed: cache})
			}()
		}
		wg.Wait()
		for i := range files {
			if !reflect.DeepEqual(got[i].Tokens, want[i].Tokens) || !reflect.DeepEqual(got[i].Errors, want[i].Errors) {
				t.Fatalf("round %d, file %d: with the cache\n%v\n%v\nwithout\n%v\n%v", round, i, got[i].Tokens, got[i].Errors, want[i].Tokens, want[i].Errors)
			}
		}
	}
}
