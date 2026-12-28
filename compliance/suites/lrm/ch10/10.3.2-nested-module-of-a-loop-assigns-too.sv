// lrm: 10.3.2 23.4 27.4
// expect: error
// kind: semantic
// error-line: 9
// The loop makes instances of inner, each with an assignment to k.
module top (output logic k);
  assign k = 0;
  module inner;
    assign k = 1;
  endmodule
  for (genvar i = 0; i < 2; i++) begin : g
    inner u ();
  end
endmodule
