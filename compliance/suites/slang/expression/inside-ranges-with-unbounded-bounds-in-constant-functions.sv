
function automatic int f(int n);
    return (n inside {[5:$]} ? 4 : 2) + (n inside {[$:3]} ? 8 : 0);
endfunction

module m;
    localparam int P = f(10);
    logic [f(10):0] x;
    logic [f(1):0] y;
    case (f(10))
        4: begin : g end
    endcase
endmodule
