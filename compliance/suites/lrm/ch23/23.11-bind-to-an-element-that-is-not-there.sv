// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 12
// x has no element 2.
module chk;
endmodule
module m;
endmodule
module top; m x[2](); endmodule
bind top.x [1] chk c();
bind top.x [2] chk d();
