/*
:name: cont_assignment_strength_supply1_weak0
:description: supply1 weak0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (supply1, weak0) w = a & b;
endmodule