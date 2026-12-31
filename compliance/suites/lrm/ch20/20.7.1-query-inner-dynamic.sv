// lrm: 20.7.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  int data[3][][5];
  initial $display("%d", $size(data, 2));
endmodule
