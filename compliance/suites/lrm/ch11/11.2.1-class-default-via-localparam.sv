// lrm: 11.2.1 6.20.4 8.25.1
// expect: error
// kind: semantic
// error-line: 7
class A #(int N=3);
  static int z=5;
  localparam K=z;
  class C #(int M=K);
    typedef bit [M:1] V;
  endclass
endclass
module top;
  A#(9)::C#()::V x;
endmodule
