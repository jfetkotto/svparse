
interface I;
    int i;
    modport m (input i);
endinterface

module bar #(parameter int foo);
    wire l;
    localparam int bar = foo;
    int j = int'(bar[foo]);
    if (j != 10) begin : blk
        int k = j[3.4];
    end
    int k = {};

    UnknownMod #(3, 4) m(j + 1, l, {});

    I qux1();
    I qux2[3] ();
    OtherUnknown #(.a(2)) o(qux1.m, qux2);
endmodule

module top;
endmodule
