// lrm: 21.4.2
// expect: pass
module m;
  bit [7:0] mem [8];
  int imem [4];
  initial begin
    $readmemb("data.bin", mem);
    $readmemh("data.hex", imem);
  end
endmodule
