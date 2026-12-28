// lrm: 9.2.2.2 23.4 27.5
// expect: error
// kind: semantic
// error-line: 9
// Another process writes what the always_comb of inner does.
module top (input logic a, output logic k);
  always_comb k = a;
  module inner;
    always_comb k = !a;
  endmodule
  if (1) begin : g
    inner u ();
  end
endmodule
