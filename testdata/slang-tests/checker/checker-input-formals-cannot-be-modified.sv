
checker c(logic a, input logic b, untyped u, output logic o, input logic clk);
    always_comb a = 1;
    assign b = 1;
    always_ff @(posedge clk) u <= 1;
    always_comb o = a;

    logic v;
    always_comb v = a & b;
endchecker

module top;
    logic l, m, n, p, clk;
    c i(l, m, n, p, clk);
endmodule
