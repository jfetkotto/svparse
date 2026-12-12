// lrm: 21.5.1
// expect: pass
module m;
  bit [3:0] [7:0] mem [4];
  initial $writememh("out.hex", mem);
endmodule
