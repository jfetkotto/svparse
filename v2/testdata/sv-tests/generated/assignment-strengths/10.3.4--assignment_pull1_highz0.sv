/*
:name: cont_assignment_strength_pull1_highz0
:description: pull1 highz0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (pull1, highz0) w = a & b;
endmodule