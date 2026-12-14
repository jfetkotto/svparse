
module m;
    logic [3:0] current_num [16];
    logic comps [8];
    genvar i;
    generate for (genvar i=0; i < 8; i++) begin : g_COMP_BLOCKS
        assign comps[i] = current_num[0 +: i+1]==current_num[i+1 +: i+1];
    end endgenerate
endmodule
