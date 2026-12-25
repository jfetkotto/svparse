// lrm: 8.25
// expect: error
// kind: semantic
// error-line: 13
//
// The class only qualifies the type.
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  C#(1, 2)::t x;
  initial x = 0;
endmodule
