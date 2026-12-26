// lrm: 6.16 11.4.12.2
// expect: error
// error-line: 9
module m;
  int i = 2;
  bit [15:0] r;
  initial begin
    // The multiplier is not constant, so this is a string, not a vector.
    r = {i{"Hi"}};
  end
endmodule
