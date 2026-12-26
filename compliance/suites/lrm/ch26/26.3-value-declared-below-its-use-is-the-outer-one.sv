// lrm: 26.3
// expect: pass
// Only what is declared before the point of a reference is locally visible, so
// a name used above a declaration of its block is that of the scope around it.
class C #(int p = 1, type T = int);
  localparam int V = p;
endclass
module m;
  parameter int N = 3;
  typedef logic [4:0] t;
  if (1) begin : g
    localparam int A = N;
    localparam int B = C#(N)::V;
    localparam int D = $bits(t);
    logic [N:0] x;
    C#(N, t) c;
    int N;
    string t;
    if (A != 3 || B != 3 || D != 5 || $bits(x) != 4) $error("the names are those of m");
  end
endmodule
