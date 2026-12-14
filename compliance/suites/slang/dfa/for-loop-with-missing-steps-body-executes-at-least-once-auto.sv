
module Test;
  logic [3:0] a;
  always_comb begin
    automatic int i;
    for (i = 0; i < 4; ) begin
      a[i] = 1'b1;
      i++;
    end
  end
endmodule
