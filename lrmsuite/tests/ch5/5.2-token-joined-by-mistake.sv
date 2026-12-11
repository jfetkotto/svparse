// lrm: 5.2
// expect: error
// kind: syntax
// "a ++ + b" has no operand for the increment.
module m;
  int a = 5, b = 3, c;
  initial c = a ++ + ;
endmodule
