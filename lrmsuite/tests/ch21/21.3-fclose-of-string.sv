// lrm: 21.3.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  struct { int a; } st;
  initial $fclose(st);
endmodule
