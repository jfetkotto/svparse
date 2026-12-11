// lrm: 21.3 21.3.1 21.3.2 21.3.3 21.3.4 21.3.5 21.3.6 21.3.7 21.3.8
// expect: pass
module m;
  int fd, n, c;
  string s, line;
  logic [7:0] v;
  logic [7:0] mem [4];
  initial begin
    fd = $fopen("f.txt");
    fd = $fopen("f.txt", "w");
    $fdisplay(fd, "x %d", n);
    $fwrite(fd, "x");
    $fstrobe(fd, "x");
    $fmonitor(fd, "x");
    $fdisplayb(fd, v);
    $fclose(fd);
    $swrite(s, "x %d", n);
    $sformat(s, "x %d", n);
    s = $sformatf("%d", n);
    c = $fgetc(fd);
    n = $ungetc(c, fd);
    n = $fgets(line, fd);
    n = $fscanf(fd, "%d", n);
    n = $sscanf("1", "%d", n);
    n = $fread(v, fd);
    n = $fread(mem, fd);
    n = $ftell(fd);
    n = $fseek(fd, 0, 0);
    n = $rewind(fd);
    $fflush(fd);
    $fflush;
    n = $ferror(fd, s);
    n = $feof(fd);
    $readmemh("m.hex", mem);
    $readmemb("m.bin", mem, 0, 3);
    $writememh("m.hex", mem);
    $writememb("m.bin", mem, 0, 3);
  end
endmodule
