// lrm: 6.19
// expect: pass
//
// With the default of n two members would have one value, but nothing names that
// specialization.
class A #(int n = 1);
  localparam int V = n;
endclass
class C #(int n = 1);
  typedef enum {P1 = n, R1 = 1} e;
  typedef enum {P2 = A#(n)::V, R2 = 1} f;
  e x;
  f y;
endclass
module m;
  C#(2) a;
  C#(3) b;
  initial begin a = new; b = new; end
endmodule
