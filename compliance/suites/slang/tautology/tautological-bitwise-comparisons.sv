
module m;
    logic [7:0] x;
    logic [3:0] a;
    logic c;

    always_comb begin
        c = (x & 8'h4) == 8'h8;
        c = (x | 8'h4) != 8'h1;
        c = 8'h8 === (8'h4 & x);
        c = (a & 3) == 7;

        // None of these warn.
        c = (x & 8'h4) == 8'h4;
        c = (x | 8'h4) == 8'h5;
        c = (x & 8'h4) < 8'h4;
    end
endmodule
