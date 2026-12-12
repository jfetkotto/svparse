// lrm: 21.5.2
// expect: pass
module m;
  bit [7:0] mem [8];
  initial $writememb("out.bin", mem);
endmodule
