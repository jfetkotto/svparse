// lrm: 8.25
// expect: error
// kind: semantic
module m;
  class Box #(type T); T v; endclass
  Box #() a;
endmodule
