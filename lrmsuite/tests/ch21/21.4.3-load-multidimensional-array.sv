// lrm: 21.4.3
// expect: pass
module m;
  logic [7:0] mem [2][4];
  initial $readmemh("data.hex", mem);
endmodule
