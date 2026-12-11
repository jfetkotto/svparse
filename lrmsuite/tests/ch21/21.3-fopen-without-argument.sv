// lrm: 21.3.1
// expect: error
// kind: semantic
module m;
  int fd;
  initial fd = $fopen();
endmodule
