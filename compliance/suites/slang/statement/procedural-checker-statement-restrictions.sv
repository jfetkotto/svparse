
module m;
    checker c;
    endchecker

    function foo;
        c c1();
    endfunction

    initial begin
        fork
            c c1();
        join
    end
endmodule
