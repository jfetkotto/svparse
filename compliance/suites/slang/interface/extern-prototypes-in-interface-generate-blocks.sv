
interface I;
    if (1) begin : g
        extern task t();
        extern function int f(int a);
    end
endinterface

module m;
    if (1) begin : g
        extern task t();
    end
endmodule

module top;
    I i();
    m m1();
endmodule
