
module bar;
    for (genvar i = 0; i < 1024; i++) begin : blk1
        for (genvar j = 0; j < 1024; j++) begin : blk2
        end
    end
endmodule
