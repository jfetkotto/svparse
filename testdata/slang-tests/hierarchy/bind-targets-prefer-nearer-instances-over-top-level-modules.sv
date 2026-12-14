
module chk;
endmodule

module leaf;
endmodule

module y;
    leaf u();
endmodule

module w;
endmodule

module child;
    bind u chk c1();
    bind top.u chk c2();
    bind leaf: top.u chk c3();
endmodule

module x;
    leaf u();
    y top();
    child c();
endmodule

module top;
    leaf u();
    x x();
    w w1();
endmodule

bind w chk c4();
