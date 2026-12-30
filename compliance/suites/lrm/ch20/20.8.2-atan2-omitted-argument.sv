// lrm: 20.8.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  real value;
  initial value = $atan2(1,);
endmodule
