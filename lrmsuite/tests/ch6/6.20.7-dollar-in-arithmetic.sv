// lrm: 6.20.7
// expect: error
// kind: semantic
// error-line: 6
module m;
  localparam int X = $ + 1;
endmodule
