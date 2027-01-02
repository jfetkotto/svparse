// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 7
class J;
  static function int p(int x);
    int seed=1; return $dist_uniform(seed,1,4);
  endfunction
  static function int h(); return 3; endfunction
endclass
class C;
  static function int f();
    if (0) return J::p(1);
    return J::h();
  endfunction
endclass
module top;
  localparam int Y=C::f();
  if (Y != 3) $error("wrong result");
endmodule
