// lrm: 27.5 6.5
// expect: error
// kind: semantic
// error-line: 9
// The block is instantiated in u, and so v has two continuous assignments there.
module m #(parameter bit P = 0) (output logic v);
  assign v = 0;
  if (P) begin : g
    assign v = 1;
  end
endmodule
module top (output logic a, b);
  m t (.v(a));
  m #(.P(1)) u (.v(b));
endmodule
