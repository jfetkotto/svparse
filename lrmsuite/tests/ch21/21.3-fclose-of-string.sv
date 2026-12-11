// lrm: 21.3.1
// expect: error
// kind: semantic
module m;
  struct { int a; } st;
  initial $fclose(st);
endmodule
