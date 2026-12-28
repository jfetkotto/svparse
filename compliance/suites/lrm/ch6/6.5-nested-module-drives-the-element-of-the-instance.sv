// lrm: 6.5 11.5.3 23.10
// expect: pass
// The nested module drives k[2] and k[3] here, whatever the default says.
module outer #(parameter int N = 0) (output logic [3:0] k);
  assign k[1:0] = 0;
  module inner #(parameter int M = 0);
    assign k[N+M] = 1;
  endmodule
  for (genvar i = 0; i < 2; i++) begin : g
    inner #(i) u ();
  end
endmodule
module top (output logic [3:0] y);
  outer #(2) a (y);
endmodule
