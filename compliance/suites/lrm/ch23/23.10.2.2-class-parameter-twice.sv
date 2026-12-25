// lrm: 23.10.2.2
// expect: error
// kind: semantic
// error-line: 14
//
// A class takes the parameter lists of an instance (LRM 8.25).
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  int i;
  initial i = C#(.p(1), .p(2))::q;
endmodule
