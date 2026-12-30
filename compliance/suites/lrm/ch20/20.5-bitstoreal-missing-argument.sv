// lrm: 20.5
// expect: error
// kind: semantic
// error-line: 7
module m;
  real value;
  initial value = $bitstoreal();
endmodule
