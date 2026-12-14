// lrm: 21.3.4.3
// expect: pass
module m;
  int fd, n, a, b;
  initial begin
    fd = $fopen("f.txt", "r");
    n = $fscanf(fd, "%d %d", a, b);
    n = $sscanf("1 2", "%d %d", a, b);
    $fclose(fd);
  end
endmodule
