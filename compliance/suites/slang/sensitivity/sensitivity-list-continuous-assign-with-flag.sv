
module m;
    logic a, b, y;
    function logic f(input logic x);
        return x & b;
    endfunction
    assign y = f(a);
endmodule
