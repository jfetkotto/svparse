// lrm: 8.24 8.25.1 13.4.3 20.6.2
// expect: pass
class A #(int N=3);
  extern static function int f();
  class C #(int M=f()); typedef bit [5:1] V; endclass
endclass
function int A::f(); return 5; endfunction
module top;
  A#(9)::C#()::V x;
  logic survivor;
  localparam int SIZE=$bits(x);
  if (SIZE!=5) $error("expected 5 bits");
endmodule
