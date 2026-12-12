// lrm: 8.25
// expect: error
// kind: semantic
// error-line: 7
module m;
  class Box #(int N = 1); endclass
  Box #(1, 2) a;
endmodule
