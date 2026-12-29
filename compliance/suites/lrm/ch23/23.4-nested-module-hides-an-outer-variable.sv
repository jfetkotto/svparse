// lrm: 23.4 23.9 6.19.3
// expect: pass
// q is the int of inner, not the enum around it.
module top;
  typedef enum {A, B} e_t;
  e_t q;
  module inner;
    int q;
    assign q = 3;
  endmodule
  inner u ();
endmodule
