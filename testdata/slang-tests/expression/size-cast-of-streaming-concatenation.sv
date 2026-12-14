
module m;
    localparam logic [3:0] x = 4'hA;
    localparam p = 16'({>>{x}});
    localparam q = 8'({<<4{x, 4'h5}});
    wire [2:0] r = 3'({>>{x}});
endmodule
