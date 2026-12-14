
module t;
  int counts[8];
  initial begin
    for (int i = 0; i < 10; ++i) begin
      randsequence(main)
        main: count_1;
        count_1: { ++counts[++i]; };
      endsequence
    end
    $finish;
  end
endmodule
