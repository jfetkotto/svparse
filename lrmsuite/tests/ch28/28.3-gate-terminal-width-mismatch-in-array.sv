// lrm: 28.3.5
// expect: error
// kind: semantic
module m; wire [3:0] v; wire [5:0] w; and g [3:0] (v, w, w); endmodule
