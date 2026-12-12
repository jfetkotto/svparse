package preprocessor

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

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
