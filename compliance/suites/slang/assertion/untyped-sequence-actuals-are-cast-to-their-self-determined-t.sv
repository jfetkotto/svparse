
module m;
    logic clk;
    logic [1:0] a2, b2;
    sequence st(q); (q == 4'hF); endsequence
    c1: cover property (@(posedge clk) st(a2 + b2));
endmodule
