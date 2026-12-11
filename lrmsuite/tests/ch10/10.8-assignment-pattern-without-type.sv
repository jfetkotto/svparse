// lrm: 10.9
// expect: error
// kind: semantic
// A pattern has no type of its own; it needs one from its context.
module m;
  initial $display('{1, 2});
endmodule
