
module m;
    localparam logic foo[10] = '{default:0};
    for (genvar i = 0; i < 10; i++) begin
        localparam int k = i == 0 ? 9 : foo[i - 1];
    end
endmodule
