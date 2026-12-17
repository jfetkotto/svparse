// lrm: 6.19
// expect: pass
// A type name that denotes logic, bit or reg may take a packed dimension as an
// enum base (footnote 19 of Syntax 6-5): b_t [1:0] is a 2-bit 4-state base,
// so the enum fits a net and holds four values.
module m;
  typedef logic b_t;
  typedef enum b_t [1:0] { A, B, C, D } e_t;
  wire e_t w;
  if ($bits(e_t) != 2) $error("the base is two bits");
endmodule
