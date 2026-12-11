// lrm: 12.7.4
// expect: pass
module m;
  int n;
  initial begin
    while (n < 3) n++;
    do n--; while (n > 0);
    do begin n++; end while (n < 2);
    while (1) break;
    forever begin if (n) break; n++; end
    forever ;
  end
endmodule
