// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 8
// L is bit and cannot be overridden, so a packed array of it is not 4-state.
module m;
  localparam type L = bit;
  wire L [1:0] a;
endmodule
