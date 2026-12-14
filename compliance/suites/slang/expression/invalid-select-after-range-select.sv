
module m;
    function int foo; return 1; endfunction

    int i;
    int j = i[3:0][0];
    int k = foo()[3:0][0];
endmodule
