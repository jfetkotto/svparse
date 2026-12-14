
module top;
  logic [3:0] a;
  always_comb begin
    for (int i = 0; i < 4; i++) begin
      if (i < 4)
        a[i] = 1'b1;
    end
  end
endmodule
