
module m;
endmodule

module n;
    I i();
endmodule

primitive foo(output a, input b);
    table 0 : 0;
    endtable
endprimitive

interface I;
    wire a, b;
    if (1) begin : blk
        m m1();
    end
    foo (a, b);
endinterface
