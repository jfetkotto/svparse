// lrm: 21.3.2 21.3
// expect: pass
// $fdisplay, $fwrite, $fstrobe and $fmonitor write to a file descriptor.
module m;
  int fd, n, c;
  string s;
  logic [7:0] mem [4];
  initial begin
    fd = $fopen("f.txt", "w+");
    $fdisplay(fd, "x %d", n);
    $fwrite(fd, "x");
    $fstrobe(fd, "x");
    $fmonitor(fd, "x");
    $fclose(fd);
  end
endmodule
