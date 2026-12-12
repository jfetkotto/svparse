package elab

import (
	"strings"
	"testing"
)

// Unpacked array concatenation, with the examples of LRM 10.10.
func TestUnpackedArrayConcatenation(t *testing.T) {
	d := mustElab(t, `module top;
  typedef int AI3 [1:3];
  localparam AI3 A3 = {1, 2, 3};
  localparam int A9 [1:9] = {A3, 4, 5, A3, 6};
  localparam int A9b [1:9] = {A3, 4, AI3'{5, 6, 7}, 8, 9};
  localparam byte BA [2] = {4'h6, 4'hf};
  localparam byte B = {4'h6, 4'hf};
  localparam string SA [2] = {"hello", " world"};
  localparam byte S [4] = {A3[2], A3[3], 8'd7, 8'd8};
  localparam int R [2][2] = '{ {1, 2}, {3, 4} };
  localparam int RR [3][2] = {R, R[0]};

  typedef string T_SQ [$];
  function automatic string queue();
    string s1 = "S1", s2 = "S2";
    T_SQ sq = '{"element 0", "element 1"};
    sq = {s1, sq, {"element 3 is ", s2}};
    return {sq[0], "|", sq[1], "|", sq[2], "|", sq[3]};
  endfunction
  localparam string Q = queue();

  function automatic int grow();
    int q [$];
    int w [$:1];
    q = {};
    for (int i = 0; i < 4; i++) q = {q, i};
    q = {9, q};
    w = {q, q};      // a bounded queue keeps two
    return q.size() * 100 + q[0] * 10 + w.size();
  endfunction
  localparam int G = grow();

  function automatic int pass(int a [3]); return a[0] + a[2]; endfunction
  localparam int P = pass({A3[1], 5, 6});
endmodule
`, Options{})
	top := d.Find("top")
	nine := "'{32'sh00000001, 32'sh00000002, 32'sh00000003, 32'sh00000004, 32'sh00000005, 32'sh00000001, 32'sh00000002, 32'sh00000003, 32'sh00000006}"
	for name, want := range map[string]string{
		"A9":  nine,
		"A9b": "'{32'sh00000001, 32'sh00000002, 32'sh00000003, 32'sh00000004, 32'sh00000005, 32'sh00000006, 32'sh00000007, 32'sh00000008, 32'sh00000009}",
		"BA":  "'{8'sh06, 8'sh0f}",
		"B":   "8'sh6f",
		"SA":  `'{"hello", " world"}`,
		"S":   "'{8'sh02, 8'sh03, 8'sh07, 8'sh08}",
		"RR":  "'{'{32'sh00000001, 32'sh00000002}, '{32'sh00000003, 32'sh00000004}, '{32'sh00000001, 32'sh00000002}}",
		"Q":   `"S1|element 0|element 1|element 3 is S2"`,
		"G":   "32'sh00000250", // 5 elements, first 9, bounded size 2: 592
		"P":   "32'sh00000007",
	} {
		if got := paramStr(top, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

func TestUnpackedArrayConcatenationIllegal(t *testing.T) {
	for name, c := range map[string]struct{ body, want string }{
		"too few":     {"localparam int A [3] = {1, 2};", "2 elements for 3"},
		"pattern":     {"localparam int A [3] = {1, '{2, 3}};", "no type of its own"},
		"wrong type":  {"typedef enum {X} e_t; localparam e_t A [1] = {1};", "neither an element"},
		"associative": {"localparam int A [string] = {1};", "cannot be assigned"},
		"replication": {"localparam int A [9] = {9{1}};", "cannot assign"},
		"null":        {"localparam int A [1] = {null};", "null cannot"},
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := elaborate(t, "module top; "+c.body+" endmodule", Options{})
			for _, d := range ds {
				if strings.Contains(d.Message, c.want) {
					return
				}
			}
			t.Fatalf("diagnostics: %v", ds)
		})
	}
}
