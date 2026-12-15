
module m;
    logic [7:0] vec;
    logic [1:0] out;
    always @(*) out = {vec[5], vec[2]};
endmodule
