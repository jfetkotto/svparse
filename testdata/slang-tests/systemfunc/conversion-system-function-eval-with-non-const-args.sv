
module m;
    real r;
    int n;
    longint unsigned lu;
    shortreal sr;
    int unsigned ui;
    localparam int a = $rtoi(r);
    localparam real b = $itor(n);
    localparam longint unsigned c = $realtobits(r);
    localparam real d = $bitstoreal(lu);
    localparam int e = $shortrealtobits(sr);
    localparam shortreal f = $bitstoshortreal(ui);
endmodule
