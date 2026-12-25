// lrm: 8.25
// expect: error
// kind: semantic
// error-line: 14
//
// The class only qualifies the function.
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  int i;
  initial i = C#(1, 2)::f();
endmodule
