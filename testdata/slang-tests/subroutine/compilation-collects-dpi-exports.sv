
module m;
    function void f1; endfunction
    function void f2; endfunction
    export "DPI-C" function f1;
    export "DPI-C" my_f2 = function f2;
endmodule
