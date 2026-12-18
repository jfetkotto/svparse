
class C;
    int x;
endclass

module m;
    function automatic int f();
        C a = new;
        C b = new a;
        return 0;
    endfunction
    localparam int p = f();
endmodule
