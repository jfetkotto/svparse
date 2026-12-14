
const int b = 1;

interface J(wire clk);
    clocking cb @(posedge clk);
    endclocking

    interface I(input int q);
        int a;
        modport m(input .i({a, q, b}));
        modport n(input b, clocking cb);

        struct { int i; } s;
        modport o(input .q(s.i));
    endinterface

    I i(3);
endinterface

module m;
    wire clk;
    J j(clk);
endmodule
