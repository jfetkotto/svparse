
module t;
    bit failure;
    mutex c((0_r), failure);
endmodule
checker mutex(input logic [31:0] sig, output bit failure);
    assert property ($onehot0(sig)) failure = 1'b0; else failure = 1'b1;
endchecker
