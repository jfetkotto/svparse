
module leaf;
    task automatic poke; endtask
endmodule

module mid;
    leaf l1();
    leaf l2();
endmodule

module top;
    mid m1();
    mid m2();
    initial m2.l1.poke();
endmodule
