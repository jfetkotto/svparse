// lrm: 12.8
// expect: error
// kind: semantic
// error-line: 7
// A jump cannot leave a fork block.
module m;
  initial while (1) fork break; join
endmodule
