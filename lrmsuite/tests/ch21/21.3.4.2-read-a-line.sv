// lrm: 21.3.4.2
// expect: pass
module m;
  int fd, n;
  string s;
  initial begin
    fd = $fopen("f.txt", "r");
    n = $fgets(s, fd);
    $fclose(fd);
  end
endmodule
