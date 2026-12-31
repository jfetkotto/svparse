// lrm: 13.5 A.8.2
// expect: error
// kind: syntax
// error-line: 5
module m; localparam B = $bits(int sentinel); endmodule
