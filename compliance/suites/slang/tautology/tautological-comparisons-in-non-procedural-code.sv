
module m;
    logic [3:0] a;
    logic [7:0] x;
    wire w = a > 20;
    logic l = (x & 8'h0F) == 8'h1F;
endmodule
