// lrm: 6.3.2.1 6.6.4
// expect: error
// kind: semantic
// Only a trireg takes a charge strength.
module m;
  wire (large) w;
endmodule
