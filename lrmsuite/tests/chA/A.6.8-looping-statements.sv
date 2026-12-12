// lrm: A.6.8
// expect: pass
// for, foreach, while, do-while, repeat and forever, with break and continue.
module m;
  int a, arr [2];
  initial begin
    for (int i = 0; i < 2; i++) continue;
    foreach (arr[i]) a = arr[i];
    while (a) a--;
    do a++; while (a < 3);
    repeat (2) ;
    forever break;
  end
endmodule
