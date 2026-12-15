
module m;
    function automatic int f1; int x; randcase 1: x = 1; endcase return x; endfunction
    function automatic int f2; randsequence(main) main : a; a : { }; endsequence return 0; endfunction
    localparam int a = f1();
    localparam int b = f2();
endmodule
