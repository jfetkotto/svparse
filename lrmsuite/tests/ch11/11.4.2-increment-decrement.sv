// lrm: 11.4.2
// expect: pass
module m;
  int a, b;
  logic [3:0] v;
  int arr [2];
  initial begin
    a++; a--; ++a; --a;
    b = a++;
    b = ++a;
    b = a-- + 1;
    v++;
    arr[0]++;
    for (int i = 0; i < 3; i++) ;
  end
endmodule
