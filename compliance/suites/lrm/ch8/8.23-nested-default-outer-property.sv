// lrm: 8.23 8.25.1
// expect: error
// kind: semantic
// error-line: 7
class A #(int N=3);
  int z=5;
  class C #(int M=$bits(z));
    typedef bit [M:1] V;
  endclass
endclass
module top;
  A#(9)::C#()::V x;
endmodule
