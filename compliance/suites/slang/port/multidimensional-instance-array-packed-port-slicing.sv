
module top(input logic [11:0] a);
    sub u [2:1][0:2] (.d(a));
endmodule
module sub (input logic [1:0] d);
endmodule
