module top (input logic [7:0] a, input logic [3:0] n, output logic [7:0] q);
  assign q = a & n;                    // want
  assign q = a | {4'b0, n[1:0]};       // want
  assign q = a ^ n;                    // want
  logic [7:0] r;
  always_comb begin
    r = a;
    r |= n;                            // want
  end
  assign q = a
           ^ n;                        // want
endmodule
