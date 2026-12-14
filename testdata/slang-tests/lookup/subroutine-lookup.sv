
module m1;
    localparam int foo = 3;

    if (1) begin
        int a = foo;
        int b = foo();

        function int foo;
            return 4;
        endfunction
    end

endmodule
