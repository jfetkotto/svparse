/*
:name: simple_neq_xz_operator_sim
:description: minimal !== operator simulation test (without result verification)
:type: simulation elaboration parsing
:tags: 11.4.5
*/
module top(input [3:0] a, input [3:0] b, output [3:0] c);
    assign c = a !== b;
endmodule