// lrm: 8.25 8.13 23.9
// expect: pass
//
// The base of E is its parameter, so the N in E and in the class within it is
// that of B, a constant, and not the variable of the compilation unit.
int N;
class A #(int n = 1);
  localparam int V = n;
endclass
class B #(int k = 4);
  localparam int N = k;
endclass
class E #(type P = B #(3)) extends P;
  localparam int q = A #(N)::V;
  class I;
    A #(N) h;
    localparam int r = A #(N)::V;
  endclass
endclass
module top;
  E #(B #(9)) e;
endmodule
