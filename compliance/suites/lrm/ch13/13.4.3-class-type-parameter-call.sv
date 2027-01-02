// lrm: 13.4.3 8.23
// expect: pass
class J;
  static function int h(); return 3; endfunction
endclass
class C #(type T=J);
  static function int f(); return T::h(); endfunction
  extern static function int g();
endclass
function int C::g(); return T::h(); endfunction
module top;
  localparam int Y=C#(J)::f();
  localparam int Z=C#()::g();
  if (Y != 3 || Z != 3) $error("wrong helper result");
endmodule
