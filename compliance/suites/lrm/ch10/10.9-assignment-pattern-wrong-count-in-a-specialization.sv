// lrm: 10.9
// expect: error
// kind: semantic
// error-line: 6
class c #(int N = 3);
  int a [N] = '{1, 2, 3};
endclass
module m;
  c h = new;
  c #(2) k = new;
endmodule
