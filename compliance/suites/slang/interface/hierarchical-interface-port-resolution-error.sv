
interface I;
endinterface

module m(I i);
endmodule

module othertop;
    if (1) begin : foo
        I i[3]();
    end
endmodule

module top;
    m m1(othertop.foo.i[0]);
endmodule
