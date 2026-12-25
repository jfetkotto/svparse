// lrm: 8.25
// expect: error
// kind: semantic
// error-line: 13
//
// D has no default specialization: p is not given a value.
class D #(int p);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  localparam int a = D#()::q;
  int i;
  initial i = a;
endmodule
