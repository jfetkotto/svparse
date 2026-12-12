/*
:name: cont_assignment_strength_highz1_strong0
:description: highz1 strong0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (highz1, strong0) w = a & b;
endmodule