// lrm: 18.7
// expect: pass
// A name in an inline constraint is looked up in the object first, so N is the
// constant of H and not the variable of m.
class C #(int p = 1);
  localparam int V = p;
endclass
class H;
  localparam int N = 3;
  rand int x;
endclass
module m;
  H h = new;
  int N;
  initial void'(h.randomize() with { x < C#(N)::V; });
endmodule
