
module m(input [3:0] a, input [0:3] c, output [3:0] b);
    specify
        (a => b) = 1;
        (a[3] => b[0]) = 2;
        (a[1] *> b[1]) = 2;
        (a[2:1] => b[2:1]) = 2;
        (a[2:1] => b[1:0]) = 2;
        (c => b) = 1;
        (c[0] => b[3]) = 1;
        (c[3] => b[3]) = 1;
    endspecify
endmodule
