// lrm: 23.2.2.4
// expect: pass
module m (input logic [3:0] a = 4'h1, input int b = 5 + 2, output logic c = 1'b0);
endmodule
module top; m u (); endmodule
