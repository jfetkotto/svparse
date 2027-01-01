// lrm: 6.23
// expect: error
// kind: semantic
// error-line: 7
module m;
  int q[];
  if (type(q[0] + int'(1)) != type(int)) $error("expected int");
endmodule
