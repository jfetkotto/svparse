// lrm: 6.20.7
// expect: error
// kind: semantic
module m;
  localparam int X = $ + 1;
endmodule
