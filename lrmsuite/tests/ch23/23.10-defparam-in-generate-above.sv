// lrm: 23.10.1
// expect: error
// kind: semantic
// error-line: 10
// A defparam in a generate block cannot reach a parameter outside it.
module sub #(parameter int P = 1) (); endmodule
module top;
  sub u ();
  if (1) begin : g
    defparam top.u.P = 2;
  end
endmodule
