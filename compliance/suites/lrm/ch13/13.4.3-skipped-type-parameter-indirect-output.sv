// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 8
class J;
  static function int q(output int v); v=0; return 1; endfunction
  static function int p(int x);
    int a; return q(a);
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
