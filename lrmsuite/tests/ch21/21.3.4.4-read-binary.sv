// lrm: 21.3.4.4
// expect: pass
module m;
  int fd, n;
  logic [7:0] r;
  logic [7:0] mem [4];
  initial begin
    fd = $fopen("f.bin", "rb");
    n = $fread(r, fd);
    n = $fread(mem, fd, 0, 4);
    $fclose(fd);
  end
endmodule
