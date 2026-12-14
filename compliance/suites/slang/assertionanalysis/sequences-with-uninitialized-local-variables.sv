
module m(input a, clk);

  sequence s1(local input int i, local output int j);
    i ##1 (1, j++) ##1 (j, j = 1) ##1 j;
  endsequence

  property p1;
    int i;
    int j = i;
    int k;
    (@ (posedge clk) (1, i = 1)) and i and s1(i, k) ##1 k;
  endproperty

  assert property (@(posedge clk) p1);

endmodule
