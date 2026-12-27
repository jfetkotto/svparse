// lrm: 6.19 23.10
// expect: pass
// The values of names declared in a header rest on the parameters of each
// instance, as those of an enum in the body do.
module m #(int W = 1, int R = 1, type T = enum {A = W, B}) (input enum {C = 2 * W, D} p);
  localparam int x = B, y = D;
  if (x != R + 1) $error("B = %0d", x);
  if (y != 2 * R + 1) $error("D = %0d", y);
endmodule
module top;
  m u1 (.p());
  m #(.W(9), .R(9)) u2 (.p());
  m #(.W(4), .R(4), .T(int)) u3 (.p());
endmodule
