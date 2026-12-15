// lrm: 35.5.1 35.5
// expect: pass
// An imported function completes at once and takes input, output and inout
// arguments; an imported task may consume time.
module m;
  import "DPI-C" function void f(input int a, output int b, inout int c);
  import "DPI-C" task t(input int a);
  int x, y;
  initial begin
    f(1, x, y);
    t(2);
  end
endmodule
