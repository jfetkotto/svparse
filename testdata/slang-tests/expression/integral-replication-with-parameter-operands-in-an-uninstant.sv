
module m #(parameter int unsigned N = 8, parameter logic E = 1'b0, parameter S = "ab")
          (input logic [N-1:0] a, output logic [N-1:0] y, output logic [N-1:0] z);
    assign y = a | ~{N{E}};
    always_comb z = ({N{E}} + 1'b1) & ({N{E}} ? a : '0);
    string s;
    initial s = {N{S}};
endmodule

module top(input logic a, output logic b);
    assign b = a;
endmodule
