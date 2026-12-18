
module sub #(parameter P = 1, Q = 2) ();
endmodule

module top;
    sub x();
    sub y();
endmodule

config cs;
    design sub;
endconfig

config cs2;
    design sub;
    instance sub use #(.Q(7));
endconfig

config ct;
    design top;
    instance top.x use cs #(.P(5)) : config;
    instance top.y use cs2 #(.P(6)) : config;
endconfig
