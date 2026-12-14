
module m;
    import "DPI-C" function void c_inc(inout int v);
    import "DPI-C" c_inc = function void c_inc2(input int v);
endmodule
