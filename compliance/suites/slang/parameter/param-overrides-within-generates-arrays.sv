
module m;
    parameter int foo = 0;
    if (foo == 12) begin : blk
        $info("Hello");
    end
endmodule

module top;
    m m1[8:1][2:5]();
    defparam m1[2][3].foo = 12;
endmodule
