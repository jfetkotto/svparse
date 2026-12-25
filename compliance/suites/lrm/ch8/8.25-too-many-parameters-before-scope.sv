// lrm: 8.25
// expect: error
// kind: semantic
// error-line: 14
//
// The rules for a parameter list are those of an instance, wherever it is
// written.
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  localparam int a = C#(1, 2)::q;
  int i;
  initial i = a;
endmodule
