// lrm: 30.3
// expect: error
// kind: syntax
module m (input a, output y);
  specify
    (a => y) = 1;
endmodule
