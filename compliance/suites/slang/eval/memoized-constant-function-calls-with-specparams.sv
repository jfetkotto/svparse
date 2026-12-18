
module m(input a, output b);
    specparam S = 5;
    function automatic int f(int n);
        int s = 0;
        for (int i = 0; i < 100; i++) s += i;
        return s + n + m.S;
    endfunction

    specify
        (a => b) = f(1);
    endspecify

    localparam int P = f(1);
endmodule
