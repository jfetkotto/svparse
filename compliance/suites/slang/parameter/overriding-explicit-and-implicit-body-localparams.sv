
module a; localparam q = 1; endmodule
module b #(p = 1); parameter q = 2; endmodule
module top;
    a #(.q(2)) u1();
    b #(.q(3)) u2();
endmodule
