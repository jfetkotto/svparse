// lrm: 10.8 10.9.1
// expect: pass
module m;
  int a [3] = '{1, 2, 3};
  int b [2][2] = '{'{1, 2}, '{3, 4}};
  int c [4] = '{default: 9};
  int d [4] = '{0: 1, 3: 2, default: 0};
  int e [4] = '{2{5, 6}};
  int f [] = '{1, 2};
  int q [$] = '{1, 2};
  logic [7:0] v = '{default: 1'b1};
  logic [1:0][3:0] p = '{4'h1, 4'h2};
endmodule
