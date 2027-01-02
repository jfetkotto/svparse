// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 7
class A;
  static int z = 4;
  extern static function int f(int x=z);
endclass
function int A::f(int x);
  return x;
endfunction
module top;
  localparam int Y = A::f(2);
endmodule
