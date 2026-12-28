// lrm: 23.4 27.4
// expect: pass
// Each iteration instantiates inner, so it has no instance of its own.
module top;
  module inner #(parameter int P = 1) ();
    if (P == 1) $error("nothing has the default");
  endmodule
  for (genvar i = 0; i < 2; i++) begin : g
    inner #(2) u ();
  end
  for (genvar i = 0; i < 2; i++) inner #(3) v ();
endmodule
