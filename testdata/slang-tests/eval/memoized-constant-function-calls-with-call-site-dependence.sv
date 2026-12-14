
module m;
    localparam int A = f(10);
    localparam int B = 5;
    localparam int C = f(10);

    function automatic int f(int n);
        int s = 0;
        for (int i = 0; i < n * 10; i++) s += B;
        return s;
    endfunction
endmodule

package p1;
    function automatic int g(int n);
        int s = 0;
        for (int i = 0; i < n * 10; i++) s += p2::K;
        return s;
    endfunction
endpackage

module n;
    localparam int D = p1::g(10);
endmodule

package p2;
    localparam int E = p1::g(10);
    localparam int K = 2;
    localparam int F = p1::g(10);
endpackage

module top;
    m m1();
    n n1();
endmodule
