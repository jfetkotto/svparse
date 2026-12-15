
module m;
    logic [7:0] arr [0:3];
    logic [1:0] idx;
    logic [7:0] y;
    always_comb y = arr[idx];
endmodule
