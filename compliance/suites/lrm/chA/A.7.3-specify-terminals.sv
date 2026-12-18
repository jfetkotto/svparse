// lrm: A.7.3
// expect: pass
// Path terminals are ports, possibly selected.
module m (input [3:0] a, output [3:0] y);
  specify
    (a[0] => y[0]) = 1;
    (a[3:1] *> y[3:1]) = 2;
  endspecify
endmodule
