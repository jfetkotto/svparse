
`timescale 1ns/1ps
module sub;
    time t = 5;
    parameter P = 10;
    string s;
endmodule

`timescale 1us/1ps
module top;
    sub u();
    real r;
    initial begin
        r = $scale(u.t);
        r = $scale(u.P);
        r = $scale(u);
        r = $scale(u.s);
        r = $scale(u.t + 1);
    end
    localparam real C = $scale(u.P);
endmodule
