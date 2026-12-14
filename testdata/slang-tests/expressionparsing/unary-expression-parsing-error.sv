
module m;
  reg res;
  reg [1:0] in;
  initial begin
    res = ~ |in;
    res = ~ &in;
    res = ~ ^in;
  end
endmodule
