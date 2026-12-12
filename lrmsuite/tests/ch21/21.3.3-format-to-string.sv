// lrm: 21.3.3 21.3
// expect: pass
// $swrite, $sformat and $sformatf format into a string.
module m;
  int fd, n, c;
  string s;
  logic [7:0] mem [4];
  initial begin
    fd = $fopen("f.txt", "w+");
    $swrite(s, "%0d", 42);
    $sformat(s, "%0d", 42);
    s = $sformatf("%0d", 42);
    if (s != "42") $error("sformatf");
    $fclose(fd);
  end
endmodule
