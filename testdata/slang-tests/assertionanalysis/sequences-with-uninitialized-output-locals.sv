
module m(input a, clk);

  sequence s1(local output int i);
    1;
  endsequence

  property p1;
    int i;
    @ (posedge clk) s1(i) ##1 i != 1;
  endproperty

  assert property (@(posedge clk) p1);

endmodule
