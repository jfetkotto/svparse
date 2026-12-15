// lrm: 21.5.3
// expect: pass
module m;
  logic [7:0] mem [4:11];
  initial $writememh("out.hex", mem, 4, 11);
endmodule
