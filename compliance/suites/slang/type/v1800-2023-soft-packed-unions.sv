
function automatic logic[7:0] foo;
    union soft { logic [7:0] a; logic [5:0] b; } u;
    u.a = 8'hff;
    u.b = 6'd0;
    return u;
endfunction

module m;
    localparam p = foo();
endmodule
