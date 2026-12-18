
interface I #(parameter int foo) ();
endinterface

module M(I i[4]);
    localparam int j = i[0].foo;
endmodule

module N;
    I #(.foo(9)) i[4] ();
    M m(.i);
endmodule
