// lrm: 13.5.2
// expect: error
// kind: semantic
// error-line: 6
module m;
  task automatic t(const ref static int a, b); b = 1; endtask
endmodule
