// lrm: 30.3
// expect: error
// kind: syntax
// error-line: 8
module m (input a, output y);
  specify
    (a => y) = 1;
endmodule
