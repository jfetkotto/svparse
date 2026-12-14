
module m(input logic clk);
    int s, i, x, idx;
    int aa[int];
    string str;
    wire n;

    wire integer w1 = $random;
    int w2, w4;
    bit w3;
    assign w2 = $random();
    assign w3 = $countdrivers(n);
    assign w4 = $sscanf(str, "abc");
    a1: assert property (@(posedge clk) $random != 0);
    always @($random) x = 1;

    wire integer e1 = $random(s);
    int e2, e3, e4;
    assign e2 = $countdrivers(n, i);
    assign e3 = $sscanf(str, "%d", i);
    assign e4 = aa.first(idx);
    a2: assert property (@(posedge clk) $random(s) != 0);
    always @($random(s)) x = 2;
endmodule
