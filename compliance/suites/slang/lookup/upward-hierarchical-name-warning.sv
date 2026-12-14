
module top;
    logic flag;
    child ch();

    function int foo;
        return 1;
    endfunction
endmodule

module child;
    wire w = top.flag;
    int i = foo();
endmodule
