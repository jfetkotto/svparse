// lrm: 16.8
// expect: error
// kind: semantic
// A sequence cannot instantiate itself.
module m (input logic a);
  sequence s; a ##1 s; endsequence
endmodule
