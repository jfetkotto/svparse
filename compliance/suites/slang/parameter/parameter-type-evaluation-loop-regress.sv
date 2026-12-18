
module m #(parameter I=3, W=I+1)
          (output [W-1:0] w);
    assign w = {W{1'b0}};
endmodule
