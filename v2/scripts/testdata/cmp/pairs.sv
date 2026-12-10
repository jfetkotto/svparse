// One case for each rule pair in scripts/cmp.py, which svparse lint and slang
// -Weverything should both report at the same line.
module leaf (input logic clk, input logic d, input logic spare, output logic q);
  localparam int SPARE_P = 3;
  always_ff @(posedge clk) q <= d;
endmodule

module top (input logic clk, input logic [7:0] a, input logic signed [7:0] s,
            input logic sel, output logic [3:0] narrow, output logic [15:0] wide,
            output logic cmp, output logic lat, output logic [15:0] sel_out, output logic q,
            output logic [8:0] padded);
  logic never_read;
  assign never_read = a[0];
  assign narrow = a;
  assign wide = a;
  assign cmp = a < s;
  always_comb begin
    if (sel) lat = a[1];
  end
  always_comb begin
    case (a[1:0])
      2'd0: sel_out = 16'd1;
    endcase
  end
  assign padded = {'0, a};
  leaf u (.clk(clk), .d(), .spare(sel), .q(q));
endmodule
