
module M;
    N n1($root.M.n1.foo);
    N n2(M.n1.foo);
endmodule

module N(input logic f);
    logic foo;
endmodule
