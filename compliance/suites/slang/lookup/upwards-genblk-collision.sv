
module m;
    localparam int a = 0;
endmodule

module top;
    m genblk1();
    n n1();
endmodule

module n;
    if (1) begin
        wire a = 1;
    end

    int b = genblk1.a;
endmodule
