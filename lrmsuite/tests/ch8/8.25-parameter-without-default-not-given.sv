// lrm: 8.25
// expect: error
// kind: semantic
// error-line: 7
module m;
  class Box #(type T); T v; endclass
  Box #() a;
endmodule
