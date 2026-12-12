/*
:name: cont_assignment_strength_supply1_strong0
:description: supply1 strong0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (supply1, strong0) w = a & b;
endmodule