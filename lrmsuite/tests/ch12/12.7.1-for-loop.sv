// lrm: 12.7.1
// expect: pass
module m;
  int i, j, n;
  initial begin
    for (i = 0; i < 3; i = i + 1) n++;
    for (int k = 0; k < 3; k++) n++;
    for (int k = 0, l = 5; k < l; k++, l--) n++;
    for (i = 0, j = 1; i < 3; i++, j += 2) n++;
    for (;;) break;
    for (int k = 0; ; k++) if (k > 2) break;
    for (i = 0; i < 3; ) i++;
    for (var int k = 0; k < 3; k++) n++;
    for (int k = 0, byte c = 1; k < 3; k++) n++;
  end
endmodule
