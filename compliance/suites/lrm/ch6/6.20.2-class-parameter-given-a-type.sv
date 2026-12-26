// lrm: 6.20.2
// expect: error
// kind: semantic
// error-line: 14
//
// p is a value parameter.
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  int i;
  initial i = C#(byte)::q;
endmodule
