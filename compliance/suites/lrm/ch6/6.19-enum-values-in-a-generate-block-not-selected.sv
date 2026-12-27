// lrm: 6.19 27.5
// expect: pass
// The block is not part of the instance, so its enum has no values there.
module m #(int n = 1) ();
  if (n > 3) begin : g
    typedef enum {P = n, R = 1} e;
    e x;
  end
endmodule
module top;
  m u ();
endmodule
