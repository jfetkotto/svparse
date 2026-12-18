
module m;
    logic [7:0] vec;
    logic y;
    always_comb begin
        y = vec[3:1];
    end
endmodule
