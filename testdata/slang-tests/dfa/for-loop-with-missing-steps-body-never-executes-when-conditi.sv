
module Test;
  logic [3:0] a;
  always_comb begin
    automatic int i;
    // condition is false from the start: loop body never runs
    for (i = 10; i < 4; ) begin
      a[i] = 1'b1;
    end
  end
endmodule
