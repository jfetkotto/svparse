
module A(
    output logic [5:0][31:0] sig
);
endmodule

module B;
    logic [191:0] sig;

    A a(
        .*
    );

endmodule
