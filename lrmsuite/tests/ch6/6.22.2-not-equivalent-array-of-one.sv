// lrm: 6.22.2
// expect: error
// kind: semantic
// "int anint [0:0]" is not equivalent to int.
module m;
  typedef int anint [0:0];
  anint a;
  int i;
  initial a = i;
endmodule
