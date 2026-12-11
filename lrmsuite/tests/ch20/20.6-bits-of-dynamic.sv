// lrm: 20.6.2
// expect: error
// kind: semantic
// $bits of a dynamically sized type is not allowed in a constant context.
module m;
  int d [];
  localparam int N = $bits(d);
endmodule
