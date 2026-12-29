// lrm: 23.11 5.3
// expect: pass
// White space may stand between the tokens of a target.
module chk;
endmodule
module m;
endmodule
module top;
  m x[2]();
  m \y+z ();
endmodule
bind top.x [0] chk c();
bind m : top . x[ 1 ], $root . top . x [0] chk d();
bind top.\y+z chk e();
