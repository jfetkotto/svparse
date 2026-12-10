module top #(parameter int W = 4) (input logic [7:0] a, input logic [7:0] c, input bit [7:0] d, input logic [3:0] n,
            input int i, input signed [7:0] s, output logic [8:0] o, output real r);
  assign o = a + c;                    // same type
  assign o = a + d;                    // same width
  assign o = a + 1;                    // a constant fits
  assign o = a + W;                    // a constant differing only in sign (slang reports it)
  assign o = n + 4'd1 + a[3:0];        // all four bits
  assign o = a + '1;                   // '1 fits
  assign o = s + a;                    // sign-mixing's (slang reports it here)
  assign r = 2.5 * 3;                  // real and an integer constant
endmodule
