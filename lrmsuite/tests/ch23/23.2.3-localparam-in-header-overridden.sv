// lrm: 23.2.3
// expect: error
// kind: semantic
module sub #(localparam int L = 1) (); endmodule
module m; sub #(.L(2)) u (); endmodule
