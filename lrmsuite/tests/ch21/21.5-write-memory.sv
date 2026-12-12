// lrm: 21.5
// expect: pass
module m;
  logic [7:0] mem [0:15];
  initial begin
    $writememh("out.hex", mem);
    $writememb("out.bin", mem, 0, 7);
  end
endmodule
