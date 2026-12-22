// lrm: 13.5
// expect: error
// kind: semantic
// error-line: 8
// w is a net, not a task or function (Syntax 13-3).
module m;
  wire w;
  initial w(1);
endmodule
