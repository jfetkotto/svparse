
module Test;
  logic [3:0] a;
  always_comb begin
    automatic int i = 0;
    for (; ; i++) begin
      a[i] = 1'b1;
      if (i == 3) break;
    end
  end
endmodule
