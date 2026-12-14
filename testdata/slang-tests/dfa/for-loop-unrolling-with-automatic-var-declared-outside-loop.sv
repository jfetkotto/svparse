
module Test;
  logic [3:0] a;
  always_comb begin
    automatic int i;
    for (i = 0; i < 4; i++) begin
      a[i] = 1'b1;
    end
  end
endmodule
