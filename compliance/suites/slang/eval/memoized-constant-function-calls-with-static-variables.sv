
package p;
    function automatic int f(int n);
        static int k;
        int s = 0;
        for (int i = 0; i < 100; i++) s += i;
        return s + n + k;
    endfunction
endpackage

module m;
    localparam int P = p::f(1);
    logic [7:0] b;
    initial if (p::f(1) == 0) b = 300;
endmodule
