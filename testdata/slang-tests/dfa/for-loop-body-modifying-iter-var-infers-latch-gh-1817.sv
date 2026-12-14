
module top;
  logic a;
  always_comb begin
    for (int i = 0; i < 2; ++i) begin
      i = 2;
      if (i == 2)
        a = 1;
    end
  end
endmodule
