// lrm: 28.3.5
// expect: error
// kind: semantic
// error-line: 5
module m; wire [3:0] v; wire [5:0] w; and g [3:0] (v, w, w); endmodule
