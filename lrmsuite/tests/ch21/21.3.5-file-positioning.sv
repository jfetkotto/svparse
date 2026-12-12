// lrm: 21.3.5 21.3
// expect: pass
// $ftell gives the position; $fseek and $rewind move it.
module m;
  int fd, n, c;
  string s;
  logic [7:0] mem [4];
  initial begin
    fd = $fopen("f.txt", "w+");
    n = $ftell(fd);
    n = $fseek(fd, 0, 0);
    n = $rewind(fd);
    $fclose(fd);
  end
endmodule
