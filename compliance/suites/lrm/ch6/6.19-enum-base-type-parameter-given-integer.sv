// lrm: 6.19
// expect: pass
module sub #(parameter type T = logic);
  typedef enum T {A, B} e_t;
  e_t e;
  wire e_t w;
endmodule
module top;
  sub u1 ();
  sub #(.T(logic [3:0])) u2 ();
endmodule
