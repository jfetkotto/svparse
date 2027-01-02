// lrm: 13.4.3 8.25
// expect: pass
class J #(int N=1);
  static function int h(int x=N); return x; endfunction
  static function int p(); return $fopen("test.txt"); endfunction
endclass
class D extends J#(9); endclass
class C;
  extern static function int f();
  static function int g(bit run);
    if (run) return J#(7)::p();
    return D::h();
  endfunction
endclass
function int C::f();
  if (0) return J#(7)::h();
  return D::h();
endfunction
module top;
  if (C::f() != 9) $error("wrong specialization");
  bit run;
  initial $display("%d", C::g(run));
endmodule
