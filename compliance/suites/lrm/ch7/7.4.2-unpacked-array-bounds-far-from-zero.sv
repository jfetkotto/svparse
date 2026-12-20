// lrm: 7.4.2
// expect: pass
// A bound of a fixed-size unpacked dimension may be any integer value, so a
// small array may have large bounds.
module m;
  int a [2147483645:2147483647];
  int b [-2147483648:-2147483647];
  localparam int P [2147483645:2147483647] = '{10, 20, 30};
  initial begin
    a[2147483647] = 1;
    b[-2147483648] = a[2147483647];
  end
  if ($size(a) != 3 || $left(a) != 2147483645) $error("a");
  if ($size(b) != 2 || $low(b) != -2147483648) $error("b");
  if (P[2147483646] != 20) $error("P");
endmodule
