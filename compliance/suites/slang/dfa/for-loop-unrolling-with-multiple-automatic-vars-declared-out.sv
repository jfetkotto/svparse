
module Test;
  logic [3:0] a;
  logic [3:0] b;
  always_comb begin
    automatic int i;
    automatic int j;
    for (i = 0, j = 3; i < 4; i++, j--) begin
      a[i] = 1'b1;
      b[j] = 1'b0;
    end
  end
endmodule
