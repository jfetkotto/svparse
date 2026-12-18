// lrm: 6.7.1
// expect: pass
module sub #(parameter type T = bit);
  typedef struct packed { T a; } p_t;
  wire T [1:0] w;
  wire p_t x;
endmodule
module top;
  sub #(.T(logic)) u ();
endmodule
