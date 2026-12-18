
module HasSeq;
    logic clk, x;
    sequence s;
        @(posedge clk) x;
    endsequence
    property p;
        @(posedge clk) x;
    endproperty
endmodule

module NoSeq;
endmodule

module User;
    assert property (cfg.s);
    assert property (cfg.p);
endmodule

module A;
    HasSeq cfg();
    User u();
endmodule

module B;
    NoSeq cfg();
    User u();
endmodule

module top;
    A a();
    B b();
endmodule
