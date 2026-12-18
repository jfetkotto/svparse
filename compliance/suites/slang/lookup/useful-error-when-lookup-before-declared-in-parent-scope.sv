
module m1;

    int i;
    if (1) begin : blk
        always_comb i = foo;
        type_t something;
    end

    int foo;
    typedef logic type_t;

endmodule
