
module top;
  logic a;
  always_latch begin
    for (int i = 0; i < 2; ++i) begin
      i = 100;
      if (i == 1)
        a = 1;
    end
  end
endmodule
