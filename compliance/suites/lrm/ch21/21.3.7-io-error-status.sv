// lrm: 21.3.7 21.3
// expect: pass
// $ferror returns the last error code and puts its message in a string.
module m;
  int fd, n, c;
  string s;
  logic [7:0] mem [4];
  initial begin
    fd = $fopen("f.txt", "w+");
    n = $ferror(fd, s);
    $fclose(fd);
  end
endmodule
