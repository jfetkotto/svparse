/*
:name: cont_assignment_strength_supply1_supply0
:description: supply1 supply0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (supply1, supply0) w = a & b;
endmodule