
module m;
    localparam K = 4;

    function automatic int f;
        bit [K:0] width; // Should use localparam K
        int K;
        f = 12;
    endfunction
endmodule
