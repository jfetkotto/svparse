// lrm: 30.7.1
// expect: error
// kind: semantic
module m (input a, output y);
  specify pulsestyle_onevent nosuch; endspecify
endmodule
