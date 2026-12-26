// lrm: 6.19 23.10
// expect: pass
// The values are those the instance gives. With the defaults R would repeat the
// value of P, and Q would not fit its base.
module m #(int n = 1, int k = 9) (input enum {P = n, R = 1} e);
  typedef enum logic [1:0] {Q = k, S = 0} t;
  t x;
  if (P != 5) $error("P = %0d", P);
  if (Q != 2) $error("Q = %0d", Q);
endmodule
module top;
  m #(.n(5), .k(2)) u1 (.e());
  m #(.n(5), .k(2)) u2 (.e());
endmodule
