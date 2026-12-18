
module m;
    event ev;
    function int f_assert; assert #0 (1); return 0; endfunction
    function int f_disable; disable fork; return 0; endfunction
    function int f_trigger; -> ev; return 0; endfunction
    localparam int a = f_assert();
    localparam int b = f_disable();
    localparam int c = f_trigger();
endmodule
