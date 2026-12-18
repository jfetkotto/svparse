
module j;
endmodule

module k;
    j j1();
endmodule

module m;
    k k1();

    int foo[];
    initial begin : asdf
        $dumpvars;
        $dumpvars(1);
        $dumpvars(1, foo, m.k1, m.k1.j1);
        $dumpvars(1, 2);
        $dumpvars(1, m.asdf);
        $dumpvars(foo);

        $dumpports;
        $dumpports(m.k1, m.k1.j1);
        $dumpports(m.k1, m.k1.j1, 5);
        $dumpports(m.k1, m.k1.j1, "asdf");
        $dumpports(, "asdf");
        $dumpports("asdf");
        $dumpports(foo);
        $dumpports(foo, "asdf");
        $dumpports(3.4);
    end

endmodule
