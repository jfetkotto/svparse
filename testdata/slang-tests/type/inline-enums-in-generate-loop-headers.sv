
module m;
    for (genvar i = 0; i < $bits(enum { A = $bits(i) }) - 30; i += int'(A) - 31) begin : g1
        logic x;
    end

    genvar j;
    for (j = 0; j < $bits(enum { B = $bits(j) }) - 30; j++) begin : g2
        logic x;
    end

    for (genvar k = $bits(enum { C }) - 32; k < int'(C) + 1; k++) begin : g3
        logic x;
    end
endmodule
