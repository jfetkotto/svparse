
module leaf; endmodule
module alt; endmodule
module top;
    for (genvar i = 0; i < 2; i++) begin : g
        leaf u ();
    end
endmodule

config cfg;
    localparam int N = 1;
    design top;
    instance top.g[N].u use alt;
    instance top.g[5].u use alt;
    instance top.g[0:1].u use alt;
endconfig
