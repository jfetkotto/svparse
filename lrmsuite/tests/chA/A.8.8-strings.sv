// lrm: A.8.8
// expect: pass
// String literals with escapes, and triple-quoted strings.
module m;
  int a, b, c, d;
  int arr [4];
  logic [7:0] v;
  string s;
  real r;
  initial begin
    s = "string"; s = "esc\n\t\\\"";
    s = """triple "quoted" text""";
  end
endmodule
