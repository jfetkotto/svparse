
module m;
    localparam int i = foo();
    function int foo();
        string a, b;
        {a, b} = "asdf asdf";
    endfunction
endmodule
