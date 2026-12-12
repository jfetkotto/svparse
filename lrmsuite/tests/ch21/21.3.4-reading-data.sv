// lrm: 21.3.4 21.3
// expect: pass
// $fgetc, $ungetc, $fgets and $fscanf read from a file.
module m;
  int fd, n, c;
  string s;
  logic [7:0] mem [4];
  initial begin
    fd = $fopen("f.txt", "w+");
    c = $fgetc(fd);
    n = $ungetc(c, fd);
    n = $fgets(s, fd);
    n = $fscanf(fd, "%d", c);
    $fclose(fd);
  end
endmodule
