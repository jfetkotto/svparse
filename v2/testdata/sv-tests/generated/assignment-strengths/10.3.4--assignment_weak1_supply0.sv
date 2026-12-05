/*
:name: cont_assignment_strength_weak1_supply0
:description: weak1 supply0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (weak1, supply0) w = a & b;
endmodule