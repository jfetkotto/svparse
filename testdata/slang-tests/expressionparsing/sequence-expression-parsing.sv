
module m;
  sequence s;
    ##[0:3]a ##1 (a ##1 b ##1 c) ##0 (d ##1 e ##1 f)
        ##1 (!frame && (data==data_bus)) || foo;
  endsequence
endmodule
