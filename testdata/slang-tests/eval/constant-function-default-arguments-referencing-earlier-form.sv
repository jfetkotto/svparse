
module top;
    localparam int a = 1;
    localparam int x = 10;
    int v;

    function automatic int f(int x = 20, int y = a + x);
        return y;
    endfunction

    function automatic int g(int z);
        return f(z) + f() + f(, 3);
    endfunction

    function automatic int h(int y = v);
        return y;
    endfunction

    localparam int P1 = f();
    localparam int P2 = f(5);
    localparam int P3 = f(.y(7));
    localparam int P4 = g(2);
    localparam int P5 = h();
endmodule
