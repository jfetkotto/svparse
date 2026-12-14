
interface I;
    extern function int f();
endinterface

module m(I i);
    function int f(); return 1; endfunction

    function int i.f();
        return undefined_name;
    endfunction
endmodule

module top;
    I i();
    m m1(i);
endmodule
