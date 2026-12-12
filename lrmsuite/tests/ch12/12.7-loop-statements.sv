// lrm: 12.7
// expect: pass
module m;
  int i, s, q [$] = {1, 2, 3};
  initial begin
    for (i = 0; i < 3; i++) s += i;
    while (s > 0) s--;
    do s++; while (s < 3);
    repeat (2) s++;
    foreach (q[j]) s += q[j];
    forever begin s++; break; end
  end
endmodule
