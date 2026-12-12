// lrm: 21.3.8 21.3
// expect: pass
// $feof is nonzero once a read has passed the end of the file.
module m;
  int fd, n, c;
  string s;
  logic [7:0] mem [4];
  initial begin
    fd = $fopen("f.txt", "w+");
    n = $feof(fd);
    $fclose(fd);
  end
endmodule
