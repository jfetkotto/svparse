// lrm: 13.5.5 13.4.3
// expect: pass
class H #(int N=3);
  static function int h(int a=N, int b=2); return a+b; endfunction
endclass
class J extends H#(9); endclass
class C #(type T=H#(3));
  static function int f(); return T::h; endfunction
  extern static function int g();
endclass
function int C::g(); return T::h; endfunction
module top;
  localparam int Y=C#(J)::f();
  localparam int Z=C#()::g();
  if (Y != 11 || Z != 5) $error("wrong default arguments");
endmodule
