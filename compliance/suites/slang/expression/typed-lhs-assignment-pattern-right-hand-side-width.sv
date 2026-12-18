
module m;
    typedef logic [1:0] T;
    logic a, b;
    logic [3:0] w4;
    logic [1:0] w2;
    initial begin
        T'{a, b} = 5;
        T'{a, b} = w4;
        T'{a, b} = w2;
        T'{a, b} = '{1'b1, 1'b0};
    end
endmodule
