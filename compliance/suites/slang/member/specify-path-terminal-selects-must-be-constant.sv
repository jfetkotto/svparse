
module m(input [3:0] a, input [1:0] i, output z, output [3:0] y);
    specparam P = 1;
    assign z = a[0];
    assign y = a;
    specify
        (a[i] => z) = 1;
        (a *> y[i]) = 1;
        (a[i+:2] *> y[3:i]) = 1;
        (a[1] => z) = 1;
        (a[P] *> y[0]) = 1;
        (a[2:1] *> y[P+:2]) = 1;
    endspecify
endmodule
