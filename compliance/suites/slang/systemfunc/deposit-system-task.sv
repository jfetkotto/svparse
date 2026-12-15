
module child;
    reg r;
    reg [7:0] byte_r;
    reg [31:0] word_r;
endmodule

module top;
    child ch();

    initial begin
        // Single-bit deposit
        $deposit(ch.r, 1'b0);
        // Multi-bit deposits: value type matches the target width
        $deposit(ch.byte_r, 8'hAB);
        $deposit(ch.word_r, 32'hDEAD_BEEF);
    end
endmodule
