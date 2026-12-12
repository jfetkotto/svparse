/*
:name: cont_assignment_strength_strong1_pull0
:description: strong1 pull0 assignment test
:tags: 10.3.4
*/
module top(input a, input b);
wire (strong1, pull0) w = a & b;
endmodule