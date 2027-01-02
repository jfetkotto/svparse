// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 10
class A;
  static int z = 4;
  extern static function int f(int x=2);
endclass
function int A::f(int x);
  if (x==0) return z; return x;
endfunction
module top;
  localparam int Y = A::f();
endmodule
