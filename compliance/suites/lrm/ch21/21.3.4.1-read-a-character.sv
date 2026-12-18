// lrm: 21.3.4.1
// expect: pass
module m;
  int fd, c;
  initial begin
    fd = $fopen("f.txt", "r");
    c = $fgetc(fd);
    c = $ungetc(c, fd);
    $fclose(fd);
  end
endmodule
