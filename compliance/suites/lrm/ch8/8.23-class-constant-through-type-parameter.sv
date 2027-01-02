// lrm: 8.23 8.25
// expect: pass
class H #(int N=3);
  localparam int width=N+1;
  typedef enum int {first=N+2, second} code_t;
  code_t code;
endclass
class J extends H#(9);
endclass
class C #(type T=J);
  static function int f(); return T::width; endfunction
  extern static function int g();
endclass
function int C::g(); return T::second; endfunction

module top;
  localparam int A=C#()::f(), B=C#()::g();
  localparam int X=C#(H#(4))::f(), Y=C#(H#(4))::g();
  if (A != 10 || B != 12 || X != 5 || Y != 7) $error("wrong class constant");
endmodule
