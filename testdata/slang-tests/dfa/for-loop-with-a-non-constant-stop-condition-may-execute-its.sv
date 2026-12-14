
module Test(input int n);
  int x;
  always_comb begin
    for (int i = 0; i < n; i++)
      x = i;
  end
  assign x = 1;
endmodule
