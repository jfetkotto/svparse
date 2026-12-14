
module k;
    int n;
    initial begin : blk
        k.n = 1;
        disable k.blk;
    end
endmodule

module m;
    int n;
    k k1();
    initial begin : blk
        m.n = 1;
        m.k1.n = 2;
        disable m.blk;
    end
endmodule

module chk;
endmodule

bind m.k1 chk c();
