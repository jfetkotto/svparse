// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 8
// A type name that denotes an integer_atom_type takes no additional packed
// dimension as an enum base (footnote 19 of Syntax 6-5).
module m;
  typedef int a_t; typedef enum a_t [1:0] { A } e_t;
  localparam int W = $bits(e_t);
endmodule
