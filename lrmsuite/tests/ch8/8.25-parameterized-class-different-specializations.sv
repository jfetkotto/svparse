// lrm: 8.25
// expect: error
// kind: semantic
// error-line: 10
// Each specialization is its own type.
module m;
  class Box #(int N = 1); endclass
  Box #(1) a;
  Box #(2) b;
  initial begin a = new; b = a; end
endmodule
