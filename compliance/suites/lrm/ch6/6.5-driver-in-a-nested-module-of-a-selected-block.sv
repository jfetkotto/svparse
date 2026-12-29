// lrm: 6.5 23.4 27.5
// expect: error
// kind: semantic
// error-line: 9
// Only b selects the block that instantiates inner, which drives k too.
module outer #(parameter bit P = 0) (output logic k);
  assign k = 0;
  module inner;
    assign k = 1;
  endmodule
  if (P) begin : g
    inner u ();
  end
endmodule
module top (output logic [1:0] y);
  outer #(0) a (y[0]);
  outer #(1) b (y[1]);
endmodule
