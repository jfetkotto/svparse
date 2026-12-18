// lrm: 6.18
// expect: error
// kind: semantic
// error-line: 6
module m;
  localparam type D = E;
  localparam type E = logic;
endmodule
