
function automatic logic [3:0] foo(input logic [3:0] x);
    return x;
endfunction
module m(input logic [3:0] a); endmodule
module top;
    logic [3:0] a;
    m inst(.a(foo(a)));
endmodule
