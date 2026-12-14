
interface I #(parameter int q = 1);
    int i, j;
    modport m(input i);
endinterface

module m(I.m i);
    if (i.q == 1) begin : blk
        int j = i.j;
    end
endmodule

interface J #(parameter int r);
endinterface

module n(J j);
    if (j.r == 1) begin : blk
        int j = asdf;
    end
endmodule
