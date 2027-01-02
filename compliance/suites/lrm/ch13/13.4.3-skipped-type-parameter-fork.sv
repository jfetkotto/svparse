// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 7
class J;
  static function int p(int x);
    fork begin end join_none return x;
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
