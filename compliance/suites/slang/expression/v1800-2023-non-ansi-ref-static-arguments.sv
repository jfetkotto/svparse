
module m(a);
    ref static int a;
endmodule

module top;
    int g;
    function automatic int f;
        ref static int a;
        const ref static int b;
        return a + b;
    endfunction

    initial begin
        automatic int x;
        $display(f(g, g));
        $display(f(x, g));
    end
endmodule
