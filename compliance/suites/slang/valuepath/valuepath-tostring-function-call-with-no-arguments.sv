
function automatic logic [3:0] bar();
    return 4'hA;
endfunction
module m(input logic [3:0] a); endmodule
module top;
    m inst(.a(bar()));
endmodule
