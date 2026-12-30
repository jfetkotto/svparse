// lrm: 20.5
// expect: error
// kind: semantic
// error-line: 6
module m;
  localparam P = $shortrealtobits();
endmodule
