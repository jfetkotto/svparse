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
class C #(type T=J);
  static function int f();
    if (0) return T::p(1);
    return T::h();
  endfunction
endclass
module top;
  localparam int Y=C#(J)::f();
  if (Y != 3) $error("wrong result");
endmodule
