/*
:name: cont_assignment_strength_supply1_pull0
:description: supply1 pull0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (supply1, pull0) w = a & b;
endmodule