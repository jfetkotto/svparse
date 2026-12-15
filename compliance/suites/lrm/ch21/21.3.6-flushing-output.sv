// lrm: 21.3.6 21.3
// expect: pass
// $fflush flushes one file, or every file with no argument.
module m;
  int fd, n, c;
  string s;
  logic [7:0] mem [4];
  initial begin
    fd = $fopen("f.txt", "w+");
    $fflush(fd);
    $fflush;
    $fclose(fd);
  end
endmodule
