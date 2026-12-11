// lrm: 9.2.2.4
// expect: error
// kind: semantic
// always_ff needs one and only one event control.
module m;
  logic d, q;
  always_ff q <= d;
endmodule
