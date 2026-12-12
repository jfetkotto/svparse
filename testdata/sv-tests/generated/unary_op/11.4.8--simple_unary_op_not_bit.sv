/*
:name: simple_unary_op_not_bit
:description: minimal ~ operator simulation test (without result verification)
:tags: 11.4.8
*/
module top(input [3:0] a, output [3:0] b);
    assign b = ~a;
endmodule