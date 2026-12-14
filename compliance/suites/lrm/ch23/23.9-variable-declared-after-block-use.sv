// lrm: 23.9
// expect: error
// kind: semantic
// error-line: 8
module m;
  initial begin
    x = 1;
    int x;
  end
endmodule
