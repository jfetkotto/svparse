// lrm: 6.19
// expect: pass
// A type parameter with a packed dimension is legal as an enum base when it is given an integer vector or atom type without one.
module sub #(parameter type T = logic);
  typedef enum T [3:0] {A, B} e_t;
  e_t e;
endmodule
module top;
  sub #(.T(bit)) u ();
endmodule
