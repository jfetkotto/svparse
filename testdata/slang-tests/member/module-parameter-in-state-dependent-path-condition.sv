
module m #(parameter P = 1) (input a, output [1:0] b, output c);
    localparam int L = 2;
    specify
        if (P) (a *> b) = 1;
        if (L == 2 && a) (a => c) = 2;
    endspecify
endmodule
