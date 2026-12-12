module top #(parameter logic [31:0] N = 4) (input signed [7:0] s, input [7:0] u, input int i, input logic [3:0] n, output logic o);
  assign o = s < u;                    // want
  assign o = i == n;                   // want
  assign o = i < 32'hFFFF_FFFF;        // want
  assign o = i < N;                    // want
  assign o = u < -1;                   // want
  always_comb for (int k = 0; k < N; k++) o = u[k];  // want
endmodule

// An untyped parameter takes the type of the value an instance gives it.
module leaf #(parameter W = "inv") (input int i, output logic o);
  assign o = i < W;                    // want
  if (W > -1) begin : g                // want
    assign o = 1'b0;
  end
endmodule

module wrap (output logic o);
  leaf #(.W(32'd4)) u (.i(0), .o(o));
endmodule
