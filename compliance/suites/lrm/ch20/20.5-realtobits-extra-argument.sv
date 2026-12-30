// lrm: 20.5
// expect: error
// kind: semantic
// error-line: 6
module m;
  localparam C = $realtobits(1.0, 2.0);
endmodule
