
module m;
    int i;
    logic foo [3];

    initial begin
        assert (i > 0) i++; else i--;
        assume #0 (i < 0) else bar();
        assume #0 (i < 0);
        cover final (i != 0) bar();

        assert (foo);                           // not boolean
        cover (i != 0) else $fatal(1, "SDF");   // fail stmt not allowed
    end

    function void bar(); endfunction
endmodule
