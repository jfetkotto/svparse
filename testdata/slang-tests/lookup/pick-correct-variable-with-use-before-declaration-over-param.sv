
module m;
    localparam K = 4;

    function automatic bit[K:0] f;
        input bit [K:0] width; // Should use localparam K
        input int K;
        f = 12;
    endfunction
endmodule
