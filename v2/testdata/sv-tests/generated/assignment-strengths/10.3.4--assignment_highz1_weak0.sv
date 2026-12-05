/*
:name: cont_assignment_strength_highz1_weak0
:description: highz1 weak0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (highz1, weak0) w = a & b;
endmodule