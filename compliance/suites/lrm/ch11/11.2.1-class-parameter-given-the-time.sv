// lrm: 11.2.1
// expect: error
// kind: semantic
// error-line: 14
//
// $time is not a constant system function.
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  int i;
  initial i = C#($time)::q;
endmodule
