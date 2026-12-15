
module top;
    localparam int A = f(1);
    int y;
    initial y = g(1);
    let f(x) = x + 10;
    let g(x) = x;
    let h(x) = x * 2;
    localparam int B = h(1);
    initial y = h(2) + f(3);
endmodule
