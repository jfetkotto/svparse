typedef enum logic [1:0] { A, B, C } e_t;
module top (input signed [7:0] s, input signed [7:0] t, input [7:0] u, input [7:0] v, input int i, input e_t e, output logic o, output logic [3:0] w);
  assign o = s < t;                    // both signed
  assign o = u < v;                    // both unsigned
  assign o = s < 5;                    // a literal that is the same either way
  assign o = u == '1;                  // '0 and '1 are either
  assign o = (u + v) < 257;            // the literal stays positive
  assign o = u < (s > 0);              // a comparison is 0 or 1
  assign o = e == A;                   // enums are not compared
  assign o = i < 32'd7;                // top bit 0
  for (genvar g = 0; g < 4; g++) begin : gen
    assign w[g] = u[g] && (g < u);     // a genvar is never negative
  end
endmodule

module leaf #(parameter W = "inv") (input int i, output logic o);
  assign o = i < W;                    // W is an int here
  if (W > -1) begin : g
    assign o = 1'b0;
  end
endmodule

module wrap (output logic o);
  leaf #(.W(4)) u (.i(0), .o(o));
endmodule
