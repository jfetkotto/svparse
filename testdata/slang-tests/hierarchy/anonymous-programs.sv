
package p;
    program;
        int i;
        function int foo; return 0; endfunction
        function int bar; return 0; endfunction
    endprogram

    real foo;
endpackage

program;
    class C;
        extern function new(int r);
    endclass

    function C::new(int r);
        q.foo = p::bar();
    endfunction
endprogram

program q;
    int foo;
    C c = new(3);
endprogram

module m;
    if (1) begin : blk
        C c = new(3);
        int j = p::bar();
    end

    import p::*;
    int j = bar();
endmodule

module n;
    import p::bar;
    int j = bar();

    $unit::C c = new(3);
endmodule
