// lrm: 20.8.2
// expect: error
// kind: semantic
// error-line: 6
module m;
  localparam C = $asin(0, 1);
endmodule
