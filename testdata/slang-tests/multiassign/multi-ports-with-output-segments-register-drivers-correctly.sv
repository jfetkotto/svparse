
module m({a, b});
    input a;
    output b;
endmodule

module top;
    logic [1:0] a;
    m m1(a);

    assign a[0] = 1;
    assign a[1] = 1;
endmodule
