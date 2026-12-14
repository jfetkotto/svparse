
config cfgl;
    design rtlLib.top;
    instance top.a1 use #(.WIDTH(32));
    instance top.a2 use #(.W(top.WIDTH));
endconfig

config cfg2;
    localparam S = 24;
    design rtlLib.top4;
    instance top4.a1 use #(.W(top4.S));
    instance top4.a2 use #(.W(S));
endconfig

config cfg3;
    design rtlLib.top ;
    default liblist aLib rtlLib;
    cell m use gateLib.m ;
endconfig

config cfg6;
    design rtlLib.top;
    default liblist aLib rtlLib;
    instance top.a2 use work.cfg5:config ;
endconfig
