
module used;
    import "DPI-C" function void c_inc(inout int v);
    export "DPI-C" function inc;
    function void inc(inout int v); v++; endfunction
endmodule

module unused;
    import "DPI-C" function void c_inc(input int v);
    export "DPI-C" function inc;
    function void inc(input int v); endfunction

    export "DPI-C" task f;
    function void f; endfunction
endmodule

module top;
    if (0) begin : g
        import "DPI-C" function void c_dec(input int v);
    end
    import "DPI-C" function void c_dec(inout int v);

    used u();
endmodule
