
module m;
    for (genvar i = 0; i < $bits(enum { A }); i += 32) begin : g
        logic x;
    end
    int j = A;
endmodule
