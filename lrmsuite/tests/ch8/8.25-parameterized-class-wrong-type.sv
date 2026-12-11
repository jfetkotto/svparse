// lrm: 8.25 6.22
// expect: error
// kind: semantic
module m;
  class Box #(type T = int); T v; endclass
  Box #(string) b;
  initial begin b = new; b.v = 5; end
endmodule
