// lrm: 8.24 13.4.3
// expect: pass
class A #(int N=3);
  extern static function int f(int extra=2);
  class C #(int M=f());
    typedef bit [M:1] V;
  endclass
endclass
function int A::f(int extra);
  int width = N + extra;
  return width;
endfunction

module top;
  A#(9)::C#()::V x;
  A#(6)::C#()::V y;
  A#(9)::C#(5)::V z;
  if ($bits(x) != 11 || $bits(y) != 8 || $bits(z) != 5) $error("width");
  if (A#(9)::f(.extra(4)) != 13) $error("argument");
endmodule
