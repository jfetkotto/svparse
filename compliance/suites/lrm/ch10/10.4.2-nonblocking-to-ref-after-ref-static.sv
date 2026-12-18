// lrm: 10.4.2
// expect: error
// kind: semantic
// error-line: 6
module m;
  task automatic t(ref static bit a, ref bit r); r <= a; endtask
endmodule
