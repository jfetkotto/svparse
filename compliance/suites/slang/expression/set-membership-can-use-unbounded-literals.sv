
module m;
    localparam a = $;
    localparam b = 10;
    localparam c = 15 inside {[b:a]};
endmodule
