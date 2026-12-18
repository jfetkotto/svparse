
module m;
    typedef struct { int a, b; } T;
    function automatic int f(T s);
        case (s) matches
            '{.x, .*}: begin
                x += 5;
                return x;
            end
        endcase
        return 0;
    endfunction

    localparam int p = f('{1, 2});
endmodule
