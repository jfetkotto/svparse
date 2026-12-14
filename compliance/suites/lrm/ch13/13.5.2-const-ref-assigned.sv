// lrm: 13.5.2
// expect: error
// kind: semantic
// error-line: 6
module m;
  task automatic t(const ref int a); a = 1; endtask
endmodule
