// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 10
class A;
  static int z = 4;
  extern static function int size();
endclass
function int A::size();
  return z;
endfunction
module top;
  localparam int SIZE = A::size();
endmodule
