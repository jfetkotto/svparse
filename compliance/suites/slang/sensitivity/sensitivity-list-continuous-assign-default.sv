
module m;
    logic a, b, y;
    function logic f(input logic x);
        return x & b;   // b is an upward reference inside the function
    endfunction
    assign y = f(a);
endmodule
