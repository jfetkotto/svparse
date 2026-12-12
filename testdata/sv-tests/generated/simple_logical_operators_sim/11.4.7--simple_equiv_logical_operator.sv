/*
:name: simple_equiv_logical_operator_sim
:description: minimal <-> operator simulation test (without result verification)
:type: simulation elaboration parsing
:tags: 11.4.7
*/
module top(input a, input b, output c);
    assign c = a <-> b;
endmodule