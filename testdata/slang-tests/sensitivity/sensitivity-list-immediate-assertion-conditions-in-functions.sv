
module m;
    logic a, b, y;
    function automatic void check();
        assert (b);
    endfunction
    always_comb begin
        y = a;
        check();
    end
endmodule
