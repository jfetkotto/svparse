// lrm: 21.3.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  int fd;
  initial fd = $fopen();
endmodule
