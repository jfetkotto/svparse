
interface I;
    logic x;
    modport a(export task t());
    modport b(input x);
endinterface

module m(I.a i);
    task i.t(); endtask
endmodule

module top;
    I i();
    m m1(i.a);
endmodule
