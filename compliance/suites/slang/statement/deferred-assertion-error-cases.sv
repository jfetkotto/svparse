
module m;
    function void f1; endfunction
    function void f2(int i, output int o); endfunction
    function automatic void f3(int i, ref r); endfunction
    function int error_code(); return (0); endfunction

    int i;
    string s;
    initial begin
        automatic logic r;
        assume #0 (i < 0) i++; else f1();
        assert #0 (i < 0) void'($bits(i));
        assert #0 (i < 0) f2(i, i);
        assert #0 (i < 0) f3(i, r);
        assert #0 (i < 0) $swrite(s, "%d", i);
        assert #0 (i < 0) error_code();
        assert #0 (i < 0) void'(error_code());
    end
endmodule
