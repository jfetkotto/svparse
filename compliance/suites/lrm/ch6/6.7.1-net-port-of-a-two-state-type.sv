// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 8
// The data type of a net port is 4-state integral, as for any net.
module m (
  input wire logic [1:0] ok,
  input wire bit [1:0] a
);
endmodule
