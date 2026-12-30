// lrm: 20.7
// expect: error
// kind: semantic
// error-line: 7
module m;
  int data[3][][5];
  localparam int N = $size(data, 1);
endmodule
