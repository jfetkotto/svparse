
module m;
    localparam int P = 2;
    bit clk;
    int i, j, modvar;

    covergroup cg(ref int rr, input int a) @(posedge clk);
        cpi: coverpoint i { bins lo = {[0:3]}; bins hi = {[4:7]}; }
        cpj: coverpoint j { bins lo = {[0:3]}; bins hi = {[4:7]}; }
        crs: cross cpi, cpj {
            bins b1 = crs with (cpi > cpj) matches modvar;
            bins b2 = crs with (cpi < cpj) matches rr;
            bins b3 = crs with (cpi > a) matches P;
            bins b4 = crs with (cpi == cpj) matches a;
            bins b5 = crs with (cpi != cpj) matches $;
        }
    endgroup

    cg c = new(modvar, 2);
endmodule
