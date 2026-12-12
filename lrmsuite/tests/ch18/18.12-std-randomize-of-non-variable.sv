// lrm: 18.12
// expect: error
// kind: semantic
// error-line: 7
module m;
  int ok;
  initial ok = std::randomize(5);
endmodule
