/*
:name: cont_assignment_strength_strong1_strong0
:description: strong1 strong0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (strong1, strong0) w = a & b;
endmodule