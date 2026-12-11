// lrm: 7.4.5 7.4.6
// expect: pass
// An out-of-range index is not an error at compile time; it reads x for a
// 4-state element.
module m;
  logic [7:0] a [4];
  logic [7:0] v;
  initial v = a[9];
endmodule
