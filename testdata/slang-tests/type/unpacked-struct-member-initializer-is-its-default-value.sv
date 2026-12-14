
module m;
    typedef struct { int x = 5; int y; } s_t;
    function automatic int f();
        s_t s;
        return s.x + s.y;
    endfunction
    localparam int P = f();
endmodule
