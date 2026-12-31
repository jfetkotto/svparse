// lrm: 20.7 6.23 7.12
// expect: error
// kind: semantic
// error-line: 8
module m;
  int data[4];
  int offsets[];
  localparam int A = $size(data.sum() with (item + offsets[0]));
endmodule
