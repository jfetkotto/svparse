// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 12
class J;
  static function int bad(output int x); x=1; return 0; endfunction
  static function int h(); return 3; endfunction
endclass
class C;
  static function int f();
    int v;
    if (0) return J::bad(v);
    return J::h();
  endfunction
endclass
module top;
  localparam int Y=C::f();
  if (Y != 3) $error("wrong result");
endmodule
