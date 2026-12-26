// lrm: 11.2.1 8.25
// expect: error
// kind: semantic
// error-line: 12
// type(w) is not evaluated, but the operand of the cast is.
class C #(int p = 1);
  localparam int V = p;
endclass
module m;
  logic [7:0] w;
  int v;
  initial v = C#(type(w)'(v))::V;
endmodule
