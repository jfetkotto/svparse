// lrm: 6.20.4 23.10.1
// expect: error
// kind: semantic
module child;
  localparam int L = 2;
endmodule
module m;
  child c ();
  defparam c.L = 3;
endmodule
