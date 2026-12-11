// lrm: 7.4.6
// expect: pass
// Unpacked arrays of the same type can be assigned, compared and passed;
// slices can be assigned.
module m;
  int a [4], b [4];
  bit eq;
  initial begin
    a = b;
    eq = (a == b);
    eq = (a != b);
    a[0:1] = b[2:3];
  end
endmodule
