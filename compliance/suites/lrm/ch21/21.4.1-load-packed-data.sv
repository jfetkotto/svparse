// lrm: 21.4.1
// expect: pass
module m;
  bit [3:0] [7:0] mem [4];
  initial $readmemh("data.hex", mem);
endmodule
