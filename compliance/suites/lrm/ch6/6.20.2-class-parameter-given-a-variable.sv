// lrm: 6.20.2
// expect: error
// kind: semantic
// error-line: 14
//
// A variable is none of the things a value parameter can be set to.
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  int i, v;
  initial i = C#(v)::q;
endmodule
