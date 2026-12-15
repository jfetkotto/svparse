// lrm: A.4.2
// expect: pass
// Generate regions, loops, conditionals and case hold instances.
module sub #(parameter int P = 1) (input a, output b); endmodule
module top;
  logic a;
  wire b;
  generate
    if (1) begin : g sub u7 (a, b); end
    for (genvar i = 0; i < 2; i++) begin : h sub u8 (a, b); end
    case (1) 1: begin : k end default: begin end endcase
  endgenerate
endmodule
