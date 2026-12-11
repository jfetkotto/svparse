// lrm: 8.5 8.7
// expect: pass
module m;
  class C;
    int a = 1;
    int b = a + 1;
    string s = "x";
    int arr [3] = '{1, 2, 3};
    bit [3:0] v = 4'hF;
  endclass
endmodule
