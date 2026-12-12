// lrm: 7.8.4
// expect: pass
// An integral index type is signed or unsigned as declared, and its width
// bounds the index values.
module m;
  int a [int];
  int b [int unsigned];
  int c [bit [3:0]];
  int d [byte];
  initial begin
    a[-1] = 1;
    b[32'hFFFF_FFFF] = 2;
    c[4'hF] = 3;
    d[-128] = 4;
  end
endmodule
