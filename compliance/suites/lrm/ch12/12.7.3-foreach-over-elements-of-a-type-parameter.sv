// lrm: 12.7.3
// expect: pass
module s #(parameter type T = logic [3:0]) ();
  T a [2];
  initial foreach (a[i, j]) a[i][j] = 0;
endmodule
module m;
  s u ();
endmodule
