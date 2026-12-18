
module m;
    logic [7:0] vec;
    logic [3:0] y;
    always_comb begin
        vec[3:0] = 4'h0;         // drives bits [3:0]
        y = vec[7:4];            // reads bits [7:4]
    end
endmodule
