
interface I;
    J j();
endinterface

interface J;
    parameter int p = 1;
endinterface

module m;
    I i1();
    I i2();

    n n1(i1);
    n n2(i2);

    defparam i2.j.p = 2;
endmodule

module n(I i);
    if (i.j.p == 2) begin : blk
        $info("Hello");
    end
endmodule
