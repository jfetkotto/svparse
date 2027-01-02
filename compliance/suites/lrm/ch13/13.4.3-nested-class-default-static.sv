// lrm: 13.4.3 8.25.1
// expect: error
// kind: semantic
// error-line: 7
class A #(int N=3);
  static int z=5;
  static function int f(); return z; endfunction
  class C #(int M=f()); typedef bit [M:1] V; endclass
endclass
module top;
  A#(9)::C#()::V x;
  localparam int SIZE=$bits(x);
endmodule
