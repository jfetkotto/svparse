
interface I;
    extern function int f();
    extern forkjoin task t();
endinterface

module m(I i);
    int read_by_f = 1;

    function int i.f();
        int unused_local;
        return read_by_f;
    endfunction

    task i.t();
    endtask
endmodule

module top;
    I i();
    m m1(i);
endmodule
