// lrm: A.2.1.2
// expect: pass
// A port declaration gives a direction, a net or var kind, a type and
// dimensions.
module m (input wire [3:0] i1, output var logic o1, inout tri io1, input a2);
endmodule
