// lrm: 18.12
// expect: error
// kind: semantic
module m;
  int ok;
  initial ok = std::randomize(5);
endmodule
