// lrm: 12.8
// expect: error
// kind: semantic
// A jump cannot leave a fork block.
module m;
  initial while (1) fork break; join
endmodule
