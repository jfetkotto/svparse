// lrm: 21.4
// expect: pass
module m;
  logic [7:0] mem [0:15];
  initial begin
    $readmemh("data.hex", mem);
    $readmemb("data.bin", mem, 0, 7);
  end
endmodule
